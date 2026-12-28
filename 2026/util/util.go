package util

import (
	"fmt"
	"os"
)

var _, debug = os.LookupEnv("DEBUG")

func Debug() bool {
	return debug
}

func DebugPrintf(format string, a ...any) {
	if debug {
		fmt.Fprintf(os.Stderr, format, a...)
	}
}

func DebugPrintln(a ...any) {
	if debug {
		fmt.Fprintln(os.Stderr, a...)
	}
}

func DebugPrint(a ...any) {
	if debug {
		fmt.Fprint(os.Stderr, a...)
	}
}
