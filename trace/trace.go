// Package trace vectorizes a grayscale mask into closed contours using the
// pure-Go potrace port (github.com/gotranspile/gotrace). It isolates that
// dependency and returns contours in image pixel coordinates (y-down), so
// callers can emit SVG without any coordinate flip.
package trace

import (
	"image"
	"image/color"

	"github.com/gotranspile/gotrace"
)

// Point is a coordinate in image pixel space (origin top-left, y-down).
type Point struct{ X, Y float64 }

// Segment is one piece of a contour. A corner draws two straight lines (to C2,
// the corner vertex, then to End); otherwise it is a cubic Bezier with control
// points C1, C2 to End.
type Segment struct {
	Corner bool
	C1     Point // bezier: first control point (unused for a corner)
	C2     Point // bezier: second control point / corner: the corner vertex
	End    Point // segment end point
}

// Contour is a closed traced outline: a start point and its segments.
type Contour struct {
	Start    Point
	Segments []Segment
}

// Mask reports, for a grayscale value, whether that pixel belongs to the shape
// being traced (potrace foreground).
type Mask func(v byte) bool

// Trace vectorizes img, treating pixels for which on returns true as
// foreground. Contours are returned in image pixel coordinates.
func Trace(img *image.Gray, on Mask) ([]Contour, error) {
	h := img.Bounds().Dy()
	bm := gotrace.BitmapFromGray(img, func(c color.Gray) bool { return on(c.Y) })
	paths, err := gotrace.Trace(bm, nil)
	if err != nil && err != gotrace.ErrIncomplete {
		return nil, err
	}
	// gotrace's bitmap is y-up; map traced points back to image space (y-down).
	pt := func(d gotrace.DPoint) Point { return Point{X: d.X, Y: float64(h) - d.Y} }

	var contours []Contour
	var walk func(p *gotrace.Path)
	walk = func(p *gotrace.Path) {
		for ; p != nil; p = p.Sibling {
			cu := &p.Curve
			n := cu.N
			if n > 0 {
				c := Contour{Start: pt(cu.C[n-1][2]), Segments: make([]Segment, n)}
				for i := 0; i < n; i++ {
					if cu.Tag[i] == gotrace.POTRACE_CORNER {
						c.Segments[i] = Segment{Corner: true, C2: pt(cu.C[i][1]), End: pt(cu.C[i][2])}
					} else {
						c.Segments[i] = Segment{C1: pt(cu.C[i][0]), C2: pt(cu.C[i][1]), End: pt(cu.C[i][2])}
					}
				}
				contours = append(contours, c)
			}
			walk(p.Childlist)
		}
	}
	walk(paths)
	return contours, nil
}
