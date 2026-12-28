package main

import (
	"bytes"
	"testing"
)

func TestGreet(t *testing.T) {
	buffer := bytes.Buffer{}
	Greet(&buffer, "Rex")

	got := buffer.String()
	want := "Hello, Rex"

	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
