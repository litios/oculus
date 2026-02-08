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
	cmd := exec.Command("clang", "-fsanitize-coverage=trace-pc-guard", "-o",
		path.Join(tempDir, "binfuzz"), EdgeTrackerPath, sourceFile)

	err = cmd.Run()
	if err != nil {
		return "", err
	}
	return tempDir, nil
}

func CompileEdgeTracker() error {
	cmd := exec.Command("make", "-C", "edgetracker")
	return cmd.Run()
}
