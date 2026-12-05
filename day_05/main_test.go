package main

import (
	"testing"
)

func TestOctal(t *testing.T) {
	a := octal("123")
	if a != "173" {
		t.Fatalf("octal failed: expected=173, got=%s\n", a)
	}

	b := octal(a)
	if b != "255" {
		t.Fatalf("octal failed: expected=255, got=%s\n", a)
	}
}
