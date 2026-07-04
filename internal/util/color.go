package util

import (
	"runtime"
)

var (
	ColorGreen  = "\x1b[32m"
	ColorYellow = "\x1b[33m"
	ColorRed    = "\x1b[31m"
	ColorCyan   = "\x1b[36m"
	ColorBold   = "\x1b[1m"
	ColorReset  = "\x1b[0m"
)

func init() {
	if runtime.GOOS == "windows" {
		ColorGreen = ""
		ColorYellow = ""
		ColorRed = ""
		ColorCyan = ""
		ColorBold = ""
		ColorReset = ""
	}
}
