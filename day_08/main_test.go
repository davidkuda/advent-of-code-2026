package main

import (
	"testing"
)

func TestImplementation2(t *testing.T) {
	inputS := "abcde"
	input := []byte(inputS)
	passwordStart := 60
	passwordLength := 8

	sol := solve2(input, passwordStart, passwordLength)

	expected := "dceacbed"

	if sol != expected {
		t.Fatalf("wrong result: expected=%q, got=%q\n", expected, sol)
	}
}

func TestImplementation1(t *testing.T) {
	inputS := "abcde"
	input := []byte(inputS)
	passwordStart := 60
	passwordLength := 8

	sol := solve1(input, passwordStart, passwordLength)

	expected := "dceacbed"

	if sol != expected {
		t.Fatalf("wrong result: expected=%q, got=%q\n", expected, sol)
	}
}
