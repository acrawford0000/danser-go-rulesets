package lazer

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

const workerFlag = "--lazer-library-worker"

func workerOutput(ctx context.Context, install, request string) ([]byte, error) {
	return workerOutputWithInput(ctx, install, request, nil)
}

func workerOutputWithInput(ctx context.Context, install, request string, input io.Reader) ([]byte, error) {
	if _, err := bridgePath(); err != nil {
		return nil, err
	}
	executable, err := os.Executable()
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, executable, workerFlag, install, request)
	cmd.Stdin = input
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if err != nil && stderr.Len() > 0 {
		return nil, fmt.Errorf("%s", strings.TrimSpace(stderr.String()))
	}
	return data, err
}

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
