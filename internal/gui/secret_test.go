package gui

import "testing"

func TestToHexKey(t *testing.T) {
	in := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	got, err := toHexKey(in)
	if err != nil {
		t.Fatalf("toHexKey: %v", err)
	}
	if got != in {
		t.Fatalf("got=%q", got)
	}
	derived, err := toHexKey("pass123")
	if err != nil {
		t.Fatalf("derive: %v", err)
	}
	if len(derived) != 64 {
		t.Fatalf("derived len=%d", len(derived))
	}
}
