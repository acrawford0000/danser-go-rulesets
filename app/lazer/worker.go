package lazer

import (
	"fmt"
	"os"
)

const workerFlag = "--lazer-library-worker"

// RunWorker handles an internal subprocess before Danser initializes graphics.
func RunWorker() {
	if len(os.Args) < 2 || os.Args[1] != workerFlag {
		return
	}
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "invalid arguments for the lazer library reader")
		os.Exit(2)
	}
	bridge, err := bridgePath()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code, err := runBridge(os.Args[2], bridge, os.Args[3])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(code)
}
