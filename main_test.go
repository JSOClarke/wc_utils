package main

import "testing"

func TestDigitCount(t *testing.T) {
	data := 2000000

	got := digitLength(data)
	want := 7

	if got != want {
		t.Errorf("expected but %d, but got %d", want, got)
	}
}

func TestPrintValues(t *testing.T) {
	words := 100
	bytes := 200
	nl := 300
	text := []byte("total")

	printValues(words, bytes, nl, text)
}
