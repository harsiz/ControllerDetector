// turns raw controller junk into button names and figures out what changed
package main

import (
	"fmt"
	"sort"
)

type snap struct {
	down map[string]bool
	axes map[string]int
}

type pad struct {
	kind string
	id   int
	name string
	read func() (snap, bool)
}

func (p pad) tag() string   { return fmt.Sprintf("%s%d", p.kind, p.id) }
func (p pad) label() string { return p.tag() + ": " + p.name }

func newSnap() snap {
	return snap{down: map[string]bool{}, axes: map[string]int{}}
}

var xboxBtns = []struct {
	bit  uint16
	name string
}{
	{0x0001, "DpadUp"},
	{0x0002, "DpadDown"},
	{0x0004, "DpadLeft"},
	{0x0008, "DpadRight"},
	{0x0010, "Start"},
	{0x0020, "Back"},
	{0x0040, "LS"},
	{0x0080, "RS"},
	{0x0100, "LB"},
	{0x0200, "RB"},
	{0x1000, "A"},
	{0x2000, "B"},
	{0x4000, "X"},
	{0x8000, "Y"},
}

// directinput order for ds4 and dualsense
var psBtns = []string{"Square", "Cross", "Circle", "Triangle", "L1", "R1", "L2", "R2", "Share", "Options", "L3", "R3", "PS", "Touchpad", "Mic"}

// xinput uses 30 as its own trigger threshold so same here
const trigOn = 30

func xboxSnap(btns uint16, lt, rt uint8, lx, ly, rx, ry int16, dz int) snap {
	s := newSnap()
	for _, b := range xboxBtns {
		if btns&b.bit != 0 {
			s.down[b.name] = true
		}
	}
	if lt > trigOn {
		s.down["LT"] = true
	}
	if rt > trigOn {
		s.down["RT"] = true
	}
	s.axes["LT"] = int(lt) * 100 / 255
	s.axes["RT"] = int(rt) * 100 / 255
	s.axes["LX"] = dead(int(lx)*100/32767, dz)
	s.axes["LY"] = dead(int(ly)*100/32767, dz)
	s.axes["RX"] = dead(int(rx)*100/32767, dz)
	s.axes["RY"] = dead(int(ry)*100/32767, dz)
	return s
}

func joySnap(ps bool, btns, pov uint32, ax []uint32, dz int) snap {
	s := newSnap()
	for i := 0; i < 32; i++ {
		if btns&(1<<i) == 0 {
			continue
		}
		name := fmt.Sprintf("B%d", i+1)
		if ps && i < len(psBtns) {
			name = psBtns[i]
		}
		s.down[name] = true
	}
	for _, d := range povDirs(pov) {
		s.down[d] = true
	}

	names := []string{"X", "Y", "Z", "R", "U", "V"}
	if ps {
		names = []string{"LX", "LY", "RX", "RY", "L2", "R2"}
	}
	for i, v := range ax {
		if i >= len(names) {
			break
		}
		if ps && i >= 4 {
			s.axes[names[i]] = int(v) * 100 / 65535
			continue
		}
		s.axes[names[i]] = dead(stick32(v), dz)
	}
	return s
}

// 0..65535 -> -100..100, rounded so the middle lands on 0 and not -1
func stick32(v uint32) int {
	return (int(v)*200+32767)/65535 - 100
}

func dead(v, dz int) int {
	if v > -dz && v < dz {
		return 0
	}
	return v
}

// pov is hundredths of a degree, 65535 means nothing pressed
func povDirs(pov uint32) []string {
	if pov > 35999 {
		return nil
	}
	var out []string
	if pov >= 31500 || pov <= 4500 {
		out = append(out, "DpadUp")
	}
	if pov >= 4500 && pov <= 13500 {
		out = append(out, "DpadRight")
	}
	if pov >= 13500 && pov <= 22500 {
		out = append(out, "DpadDown")
	}
	if pov >= 22500 && pov <= 31500 {
		out = append(out, "DpadLeft")
	}
	return out
}

// returns the events plus what to compare against next time.
// axes only move "last" when they actually got printed, otherwise slow drift never shows up
func diff(prev, cur snap, step int) ([]string, snap) {
	var out []string
	next := newSnap()

	for _, k := range keys(cur.down) {
		if !prev.down[k] {
			out = append(out, k+" down")
		}
		next.down[k] = true
	}
	for _, k := range keys(prev.down) {
		if !cur.down[k] {
			out = append(out, k+" up")
		}
	}

	if step <= 0 {
		return out, next
	}
	for _, k := range keys(cur.axes) {
		v, p := cur.axes[k], prev.axes[k]
		d := v - p
		if d < 0 {
			d = -d
		}
		if d >= step || (v != p && (v == 0 || v == 100 || v == -100)) {
			out = append(out, fmt.Sprintf("%s %d", k, v))
			next.axes[k] = v
		} else {
			next.axes[k] = p
		}
	}
	return out, next
}

func keys[T any](m map[string]T) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
