//go:build !linux

package main

import "fmt"

func clearSelection() ([]byte, error) { return nil, fmt.Errorf("requires X11") }
