//go:build !windows

package main

import "errors"

func setup() error {
	return errors.New("only works on windows rn")
}

func scan(dz int) []pad { return nil }
