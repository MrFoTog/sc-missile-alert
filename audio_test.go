package main

import (
	"bytes"
	"io"
	"testing"
)

func TestLoopReader(t *testing.T) {
	data := []byte{1, 2, 3, 4}
	r := &loopReader{data: data}
	got := make([]byte, 11)
	if _, err := io.ReadFull(r, got[:3]); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadFull(r, got[3:]); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, bytes.Repeat(data, 3)[:len(got)]) {
		t.Fatalf("looped data = %v", got)
	}
}
