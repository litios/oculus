package main

import (
	"os"
	"os/exec"
	"path"
)

const EdgeTrackerPath = "edgetracker/edgetracker.o"

func CompileBinary(sourceFile string) (string, error) {
	tempDir, err := os.MkdirTemp(".", "oculus")
	if err != nil {
		return "", err
	}

	binPath := path.Join(tempDir, "binfuzz")
	cmd := exec.Command("clang", "-fsanitize-coverage=trace-pc-guard", "-fsanitize=address", "-fsanitize=undefined", "-o",
		binPath, EdgeTrackerPath, sourceFile)

	err = cmd.Run()
	if err != nil {
		return "", err
	}
	return binPath, nil
}

func CompileEdgeTracker() error {
	cmd := exec.Command("make", "-C", "edgetracker")
	return cmd.Run()
}
