package decoder

import "testing"

// TestRattaRLESimpleRuns checks the basic (colorcode, length) run encoding: a
// length byte < 0x80 with the top bit clear encodes (length+1) pixels.
func TestRattaRLESimpleRuns(t *testing.T) {
	// 3 black (len byte 2 -> 3 px) then 2 gray (len byte 1 -> 2 px).
	data := []byte{codeBlack, 0x02, codeGray, 0x01}
	buf, w, h, err := NewRattaRLE().Decode(data, 5, 1, Options{Palette: DefaultPalette})
	if err != nil {
		t.Fatal(err)
	}
	if w != 5 || h != 1 {
		t.Fatalf("size = %dx%d, want 5x1", w, h)
	}
	want := []byte{
		DefaultPalette.Black, DefaultPalette.Black, DefaultPalette.Black,
		DefaultPalette.Gray, DefaultPalette.Gray,
	}
	for i := range want {
		if buf[i] != want[i] {
			t.Errorf("pixel %d = %#x, want %#x", i, buf[i], want[i])
		}
	}
}

// TestRattaRLELengthMismatch reports an error when the decoded run count does
// not fill the page.
func TestRattaRLELengthMismatch(t *testing.T) {
	data := []byte{codeBlack, 0x02} // 3 px
	if _, _, _, err := NewRattaRLE().Decode(data, 10, 1, Options{Palette: DefaultPalette}); err == nil {
		t.Errorf("expected length-mismatch error")
	}
}

// TestRattaRLEX2Fallback checks that the X2 decoder maps its extended codes and
// falls back to the raw code value for unmapped grays.
func TestRattaRLEX2Fallback(t *testing.T) {
	// codeX2Gray -> Gray; an unmapped code (0x40) -> itself.
	data := []byte{codeX2Gray, 0x00, 0x40, 0x00}
	buf, _, _, err := NewRattaRLEX2().Decode(data, 2, 1, Options{Palette: DefaultPalette})
	if err != nil {
		t.Fatal(err)
	}
	if buf[0] != DefaultPalette.Gray {
		t.Errorf("X2 gray = %#x, want %#x", buf[0], DefaultPalette.Gray)
	}
	if buf[1] != 0x40 {
		t.Errorf("X2 fallback = %#x, want 0x40", buf[1])
	}
}
