//go:build !((linux || darwin) && production)

package main

// detach is a no-op outside release builds (`wails3 dev`, `go run`) and on
// Windows, where a GUI binary doesn't hold the console anyway.
func detach([]string) (bool, error) { return false, nil }
