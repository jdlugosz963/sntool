package format

import (
	"encoding/binary"
	"reflect"
	"testing"
)

func TestParseParams(t *testing.T) {
	p := ParseParams(`<A:1><B:hello><A:2><C:>`)
	if got := p.Get("A"); got != "1" {
		t.Errorf("Get(A) = %q, want 1", got)
	}
	if got := p.All("A"); !reflect.DeepEqual(got, []string{"1", "2"}) {
		t.Errorf("All(A) = %v, want [1 2]", got)
	}
	if got := p.Get("B"); got != "hello" {
		t.Errorf("Get(B) = %q, want hello", got)
	}
	if !p.Has("C") || p.Get("C") != "" {
		t.Errorf("empty value C not handled: has=%v val=%q", p.Has("C"), p.Get("C"))
	}
	if p.Has("Z") {
		t.Errorf("Has(Z) = true, want false")
	}
}

func TestReadBlock(t *testing.T) {
	// A block at offset 4: length 3, payload "abc".
	data := make([]byte, 4)
	binary.LittleEndian.PutUint32(data, 3)
	data = append(data, 'a', 'b', 'c')
	full := append([]byte{0, 0, 0, 0}, data...) // shift block to address 4

	b, err := ReadBlock(full, 4)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "abc" {
		t.Errorf("ReadBlock = %q, want abc", b)
	}

	// address 0 is the "absent" sentinel.
	if b, err := ReadBlock(full, 0); err != nil || b != nil {
		t.Errorf("ReadBlock(0) = %q, %v; want nil, nil", b, err)
	}

	// out-of-range length must error, not panic.
	if _, err := ReadBlock(full, 4+3+1); err == nil {
		t.Errorf("ReadBlock past end: expected error")
	}
}

func TestFooterAddress(t *testing.T) {
	data := make([]byte, 8)
	binary.LittleEndian.PutUint32(data[4:], 1234)
	got, err := FooterAddress(data)
	if err != nil || got != 1234 {
		t.Errorf("FooterAddress = %d, %v; want 1234, nil", got, err)
	}
}
