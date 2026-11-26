package main

import (
	"reflect"
	"testing"
)

func TestXboxButtons(t *testing.T) {
	s := xboxSnap(0x1000|0x0200|0x0001, 0, 0, 0, 0, 0, 0, 15)
	want := map[string]bool{"A": true, "RB": true, "DpadUp": true}
	if !reflect.DeepEqual(s.down, want) {
		t.Fatalf("got %v want %v", s.down, want)
	}

	s = xboxSnap(0, 0, 0, 0, 0, 0, 0, 15)
	if len(s.down) != 0 {
		t.Fatalf("nothing pressed but got %v", s.down)
	}
}

func TestXboxTriggers(t *testing.T) {
	s := xboxSnap(0, 30, 31, 0, 0, 0, 0, 15)
	if s.down["LT"] {
		t.Fatal("LT at exactly 30 shouldnt count")
	}
	if !s.down["RT"] {
		t.Fatal("RT at 31 should count")
	}
	s = xboxSnap(0, 255, 0, 0, 0, 0, 0, 15)
	if s.axes["LT"] != 100 || s.axes["RT"] != 0 {
		t.Fatalf("trigger axes wrong %v", s.axes)
	}
}

func TestXboxSticks(t *testing.T) {
	s := xboxSnap(0, 0, 0, 32767, -32768, 3000, -3000, 15)
	if s.axes["LX"] != 100 || s.axes["LY"] != -100 {
		t.Fatalf("full tilt wrong %v", s.axes)
	}
	// 3000 is ~9%, inside the deadzone
	if s.axes["RX"] != 0 || s.axes["RY"] != 0 {
		t.Fatalf("deadzone didnt kick in %v", s.axes)
	}
	s = xboxSnap(0, 0, 0, 3000, 0, 0, 0, 0)
	if s.axes["LX"] != 9 {
		t.Fatalf("no deadzone should pass small values, got %d", s.axes["LX"])
	}
}

func TestStick32(t *testing.T) {
	cases := map[uint32]int{0: -100, 32767: 0, 32768: 0, 65535: 100}
	for in, want := range cases {
		if got := stick32(in); got != want {
			t.Errorf("stick32(%d) = %d want %d", in, got, want)
		}
	}
}

func TestDead(t *testing.T) {
	if dead(14, 15) != 0 || dead(-14, 15) != 0 {
		t.Fatal("inside deadzone should be 0")
	}
	if dead(15, 15) != 15 || dead(-15, 15) != -15 {
		t.Fatal("edge of deadzone should pass through")
	}
}

func TestPov(t *testing.T) {
	cases := []struct {
		in   uint32
		want []string
	}{
		{65535, nil},
		{0, []string{"DpadUp"}},
		{4500, []string{"DpadUp", "DpadRight"}},
		{9000, []string{"DpadRight"}},
		{13500, []string{"DpadRight", "DpadDown"}},
		{18000, []string{"DpadDown"}},
		{27000, []string{"DpadLeft"}},
		{31500, []string{"DpadUp", "DpadLeft"}},
	}
	for _, c := range cases {
		if got := povDirs(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("povDirs(%d) = %v want %v", c.in, got, c.want)
		}
	}
}

func TestJoyPs(t *testing.T) {
	// cross (bit 1), options (bit 9), and bit 20 which has no ps name
	s := joySnap(true, 1<<1|1<<9|1<<20, 9000, []uint32{0, 65535, 32767, 32767, 65535, 0}, 15)
	want := map[string]bool{"Cross": true, "Options": true, "B21": true, "DpadRight": true}
	if !reflect.DeepEqual(s.down, want) {
		t.Fatalf("got %v want %v", s.down, want)
	}
	wantAx := map[string]int{"LX": -100, "LY": 100, "RX": 0, "RY": 0, "L2": 100, "R2": 0}
	if !reflect.DeepEqual(s.axes, wantAx) {
		t.Fatalf("got %v want %v", s.axes, wantAx)
	}
}

func TestJoyGeneric(t *testing.T) {
	s := joySnap(false, 1, 65535, []uint32{65535, 0}, 15)
	if !s.down["B1"] || len(s.down) != 1 {
		t.Fatalf("got %v", s.down)
	}
	if len(s.axes) != 2 || s.axes["X"] != 100 || s.axes["Y"] != -100 {
		t.Fatalf("got %v", s.axes)
	}
	// more axes than names shouldnt panic
	s = joySnap(false, 0, 65535, make([]uint32, 9), 15)
	if len(s.axes) != 6 {
		t.Fatalf("expected 6 axes got %d", len(s.axes))
	}
}

func TestDiffButtons(t *testing.T) {
	a := newSnap()
	b := newSnap()
	b.down["A"] = true
	b.down["B"] = true

	ev, next := diff(a, b, 0)
	if !reflect.DeepEqual(ev, []string{"A down", "B down"}) {
		t.Fatalf("got %v", ev)
	}

	ev, _ = diff(next, b, 0)
	if len(ev) != 0 {
		t.Fatalf("held buttons shouldnt repeat, got %v", ev)
	}

	c := newSnap()
	c.down["B"] = true
	ev, _ = diff(next, c, 0)
	if !reflect.DeepEqual(ev, []string{"A up"}) {
		t.Fatalf("got %v", ev)
	}
}

func TestDiffAxesOff(t *testing.T) {
	b := newSnap()
	b.axes["LX"] = 80
	ev, _ := diff(newSnap(), b, 0)
	if len(ev) != 0 {
		t.Fatalf("step 0 should ignore axes, got %v", ev)
	}
}

func TestDiffAxesStep(t *testing.T) {
	last := newSnap()
	cur := newSnap()

	cur.axes["LX"] = 5
	ev, last := diff(last, cur, 10)
	if len(ev) != 0 {
		t.Fatalf("small move printed %v", ev)
	}

	// drift adds up against the last printed value, not the last read
	cur.axes["LX"] = 10
	ev, last = diff(last, cur, 10)
	if !reflect.DeepEqual(ev, []string{"LX 10"}) {
		t.Fatalf("got %v", ev)
	}

	// going back to 0 always prints even under the step
	cur.axes["LX"] = 0
	ev, last = diff(last, cur, 10)
	if !reflect.DeepEqual(ev, []string{"LX 0"}) {
		t.Fatalf("got %v", ev)
	}

	// same with hitting the max
	cur.axes["LX"] = 95
	_, last = diff(last, cur, 10)
	cur.axes["LX"] = 100
	ev, _ = diff(last, cur, 10)
	if !reflect.DeepEqual(ev, []string{"LX 100"}) {
		t.Fatalf("got %v", ev)
	}
}
