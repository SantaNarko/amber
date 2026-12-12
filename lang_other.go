//go:build !windows

package main

import "os"

// For tests on Linux / macOS: Lithuanian when LANG says so.
func systemLithuanian() bool { return len(os.Getenv("LANG")) >= 2 && os.Getenv("LANG")[:2] == "lt" }
