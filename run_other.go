//go:build !windows

package main

import "errors"

func run(scale int, selftest bool) error {
	return errors.New("desktop aquarium runs on Windows; export previews here with --export-gif or --export-sheet")
}
