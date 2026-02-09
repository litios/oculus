package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"
)

func DoRun(targetPath string, args []string, inputData []byte, shmId int) (error, error, []byte, []byte) {
	cmd := exec.Command(targetPath, args...)

	// Set the environment variable for SHM ID
	cmd.Env = append(cmd.Env, "OCULUS_SHM_ID="+fmt.Sprint(shmId))
	cmd.Env = append(cmd.Env, "ASAN_OPTIONS=abort_on_error=1:detect_leaks=0")

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err, nil, nil, nil
	}

	var stdoutBuffer, stderrBuffer bytes.Buffer
	wStdout := io.Writer(&stdoutBuffer)
	wStderr := io.Writer(&stderrBuffer)

	cmd.Stderr = wStderr
	cmd.Stdout = wStdout

	if err := cmd.Start(); err != nil {
		return err, nil, nil, nil
	}

	if len(inputData) > 0 {
		if _, err := stdin.Write(inputData); err != nil {
			stdin.Close()
			cmd.Wait()
			return err, nil, stdoutBuffer.Bytes(), stderrBuffer.Bytes()
		}
	}
	stdin.Close()
	err = cmd.Wait()

	return nil, err, stdoutBuffer.Bytes(), stderrBuffer.Bytes()
}

func CheckForCrash(err error, outputDir string, inputData []byte, stdoutBuffer, stderrBuffer []byte) bool {
	// Check if the error is actually a crash (exit signal or non-zero exit)
	if exitError, ok := err.(*exec.ExitError); ok {
		waitStatus := exitError.Sys().(syscall.WaitStatus)
		if waitStatus.ExitStatus() != 0 {
			exitCode := waitStatus.ExitStatus()
			fmt.Printf("[!] CRASH DETECTED: Exit code %d\n", exitCode)

			err := os.MkdirAll("crashes", 0755)
			if err != nil {
				fmt.Printf("[!] Failed to create crashes directory: %v\n", err)
				return true
			}

			SaveCrashExitCode(outputDir, inputData, exitCode, stdoutBuffer, stderrBuffer)
			return true
		}
	}
	return false
}

func SaveCrashExitCode(outputDir string, inputData []byte, exitCode int, stdout, stderr []byte) {
	hash := hashInput(inputData)

	filename := fmt.Sprintf("%s/crash_%s.bin", outputDir, hash)
	err := os.WriteFile(filename, inputData, 0644)
	if err != nil {
		fmt.Printf("[!] Failed to save crash input: %v\n", err)
	} else {
		fmt.Printf("[*] Crash input saved to %s\n", filename)
	}

	// Save stdout and stderr
	stdoutFilename := fmt.Sprintf("%s/crash_%s.stdout", outputDir, hash)
	err = os.WriteFile(stdoutFilename, stdout, 0644)
	if err != nil {
		fmt.Printf("[!] Failed to save crash stdout: %v\n", err)
	} else {
		fmt.Printf("[*] Crash stdout saved to %s\n", stdoutFilename)
	}

	stderrFilename := fmt.Sprintf("%s/crash_%s.stderr", outputDir, hash)
	err = os.WriteFile(stderrFilename, stderr, 0644)
	if err != nil {
		fmt.Printf("[!] Failed to save crash stderr: %v\n", err)
	} else {
		fmt.Printf("[*] Crash stderr saved to %s\n", stderrFilename)
	}
}
