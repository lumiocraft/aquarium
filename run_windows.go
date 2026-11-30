//go:build windows

package main

import "github.com/lumiocraft/lumio-aquarium/internal/overlay"

func run(scale int, self bool) error { return overlay.Run(version, scale, self) }
