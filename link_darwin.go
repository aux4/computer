//go:build cgo

package main

// Link through the system linker on macOS so Go 1.23 builds get an LC_UUID.
// Cross builds use purego without requiring the macOS SDK.

// #cgo LDFLAGS: -framework CoreGraphics
import "C"
