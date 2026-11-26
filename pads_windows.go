//go:build windows

// xinput for xbox pads, old winmm joystick api for everything else (ps etc)
package main

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	xGet *windows.LazyProc

	winmm   = windows.NewLazySystemDLL("winmm.dll")
	joyNum  = winmm.NewProc("joyGetNumDevs")
	joyPos  = winmm.NewProc("joyGetPosEx")
	joyCaps = winmm.NewProc("joyGetDevCapsW")
)

type xstate struct {
	packet         uint32
	btns           uint16
	lt, rt         uint8
	lx, ly, rx, ry int16
}

type joyInfo struct {
	size, flags       uint32
	x, y, z, r, u, v  uint32
	btns, btnNum, pov uint32
	res1, res2        uint32
}

// has to match JOYCAPSW exactly or the call writes garbage
type joyCapsW struct {
	mid, pid                  uint16
	pname                     [32]uint16
	xmin, xmax, ymin, ymax    uint32
	zmin, zmax, numBtns       uint32
	periodMin, periodMax      uint32
	rmin, rmax, umin, umax    uint32
	vmin, vmax, caps          uint32
	maxAxes, numAxes, maxBtns uint32
	regKey                    [32]uint16
	oem                       [260]uint16
}

const (
	vidSony = 0x054c
	vidMs   = 0x045e
)

func setup() error {
	for _, n := range []string{"xinput1_4.dll", "xinput1_3.dll", "xinput9_1_0.dll"} {
		d := windows.NewLazySystemDLL(n)
		if d.Load() == nil {
			xGet = d.NewProc("XInputGetState")
			break
		}
	}
	if xGet == nil && winmm.Load() != nil {
		return errors.New("couldnt load xinput or winmm, no way to read controllers")
	}
	return nil
}

func scan(dz int) []pad {
	var out []pad

	if xGet != nil {
		for i := 0; i < 4; i++ {
			i := i
			if _, ok := readX(i, dz); !ok {
				continue
			}
			out = append(out, pad{kind: "xbox", id: i, name: "Xbox controller", read: func() (snap, bool) { return readX(i, dz) }})
		}
	}

	if winmm.Load() != nil {
		return out
	}
	n, _, _ := joyNum.Call()
	for i := 0; i < int(n); i++ {
		i := i
		var info joyInfo
		if !readJoy(i, &info) {
			continue
		}
		var c joyCapsW
		r, _, _ := joyCaps.Call(uintptr(i), uintptr(unsafe.Pointer(&c)), unsafe.Sizeof(c))
		if r != 0 {
			continue
		}
		// microsoft pads already show up through xinput, dont list them twice
		if c.mid == vidMs && xGet != nil {
			continue
		}
		ps := c.mid == vidSony
		p := pad{kind: "pad", id: i, name: windows.UTF16ToString(c.pname[:])}
		if ps {
			p.kind = "ps"
			p.name = "PlayStation controller"
		}
		na := int(c.numAxes)
		if na > 6 {
			na = 6
		}
		p.read = func() (snap, bool) {
			var j joyInfo
			if !readJoy(i, &j) {
				return snap{}, false
			}
			ax := []uint32{j.x, j.y, j.z, j.r, j.u, j.v}[:na]
			return joySnap(ps, j.btns, j.pov, ax, dz), true
		}
		out = append(out, p)
	}
	return out
}

func readX(i, dz int) (snap, bool) {
	var st xstate
	r, _, _ := xGet.Call(uintptr(i), uintptr(unsafe.Pointer(&st)))
	if r != 0 {
		return snap{}, false
	}
	return xboxSnap(st.btns, st.lt, st.rt, st.lx, st.ly, st.rx, st.ry, dz), true
}

func readJoy(i int, j *joyInfo) bool {
	j.size = uint32(unsafe.Sizeof(*j))
	j.flags = 0xff // JOY_RETURNALL
	r, _, _ := joyPos.Call(uintptr(i), uintptr(unsafe.Pointer(j)))
	return r == 0
}
