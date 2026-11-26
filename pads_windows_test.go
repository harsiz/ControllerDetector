//go:build windows

package main

import (
	"testing"
	"unsafe"
)

// if these are off windows writes past the struct
func TestStructSizes(t *testing.T) {
	if n := unsafe.Sizeof(xstate{}); n != 16 {
		t.Errorf("xstate is %d want 16", n)
	}
	if n := unsafe.Sizeof(joyInfo{}); n != 52 {
		t.Errorf("joyInfo is %d want 52", n)
	}
	if n := unsafe.Sizeof(joyCapsW{}); n != 728 {
		t.Errorf("joyCapsW is %d want 728", n)
	}
}

func TestScan(t *testing.T) {
	if err := setup(); err != nil {
		t.Fatal(err)
	}
	// whatever is plugged in, every pad scan returns has to be readable
	for _, p := range scan(15) {
		if p.read == nil {
			t.Errorf("%s has no read func", p.tag())
		}
	}
}
