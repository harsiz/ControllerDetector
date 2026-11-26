// controller detector, finds xbox/ps/whatever pads and prints what you press
package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

type live struct {
	p    pad
	last snap
}

func main() {
	list := flag.Bool("list", false, "just list controllers and quit")
	axes := flag.Bool("axes", false, "also print sticks and triggers")
	dz := flag.Int("dz", 15, "stick deadzone in percent")
	step := flag.Int("step", 10, "how far an axis has to move before it prints")
	flag.Parse()

	if err := setup(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	known := map[string]*live{}
	for _, p := range scan(*dz) {
		known[p.tag()] = &live{p: p, last: newSnap()}
		fmt.Println("found", p.label())
	}
	if len(known) == 0 {
		fmt.Println("no controllers found, plug one in")
	}
	if *list {
		return
	}

	st := *step
	if !*axes {
		st = 0
	}
	fmt.Println("listening, ctrl+c to quit")

	lastScan := time.Now()
	for {
		// rescanning every loop is slow on empty xinput slots so only do it once a sec
		if time.Since(lastScan) > time.Second {
			for _, p := range scan(*dz) {
				if known[p.tag()] == nil {
					known[p.tag()] = &live{p: p, last: newSnap()}
					fmt.Println("connected", p.label())
				}
			}
			lastScan = time.Now()
		}

		for k, l := range known {
			cur, ok := l.p.read()
			if !ok {
				fmt.Println("disconnected", l.p.label())
				delete(known, k)
				continue
			}
			ev, next := diff(l.last, cur, st)
			l.last = next
			for _, e := range ev {
				fmt.Printf("[%s] %s\n", l.p.tag(), e)
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
}
