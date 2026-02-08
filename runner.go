package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"
)

func DoRun(targetPath string, args []string, inputData []byte, shmId int) error {

	cmd := exec.Command(targetPath, args...)

	// Set the environment variable for SHM ID
	cmd.Env = append(cmd.Env, "OCULUS_SHM_ID="+fmt.Sprint(shmId))
	cmd.Env = append(cmd.Env, "ASAN_OPTIONS=abort_on_error=1:detect_leaks=0")

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}

	stdErrPipe, err := cmd.StderrPipe()
	if err != nil {
		return err
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	if len(inputData) > 0 {
		if _, err := stdin.Write(inputData); err != nil {
			stdin.Close()
			cmd.Wait()
			return err
		}
	}
	stdin.Close()

	err = cmd.Wait()
	HandleCrash(err, inputData, stdoutPipe, stdErrPipe)
	return nil
}

func HandleCrash(err error, inputData []byte, stdoutPipe, stdErrPipe io.ReadCloser) {
	if err != nil {
		// Check if the error is actually a crash (exit signal or non-zero exit)
		if exitError, ok := err.(*exec.ExitError); ok {
			waitStatus := exitError.Sys().(syscall.WaitStatus)
			if waitStatus.ExitStatus() != 0 {
				exitCode := waitStatus.ExitStatus()
				fmt.Printf("[!] CRASH DETECTED: Exit code %d\n", exitCode)

				err := os.MkdirAll("crashes", 0755)
				if err != nil {
					fmt.Printf("[!] Failed to create crashes directory: %v\n", err)
					return
				}

				stdout, readErr := io.ReadAll(stdoutPipe)
				if readErr != nil {
					stdout = []byte{}
				}

				stderr, readErr := io.ReadAll(stdErrPipe)
				if readErr != nil {
					stderr = []byte{}
				}
				SaveCrashExitCode(inputData, exitCode, stdout, stderr)
			}
		}
	}
}

func SaveCrashExitCode(inputData []byte, exitCode int, stdout, stderr []byte) {
	filename := fmt.Sprintf("crashes/crash_exitcode_%d.bin", exitCode)
	err := os.WriteFile(filename, inputData, 0644)
	if err != nil {
		fmt.Printf("[!] Failed to save crash input: %v\n", err)
	} else {
		fmt.Printf("[*] Crash input saved to %s\n", filename)
	}

	// Save stdout and stderr
	stdoutFilename := fmt.Sprintf("crashes/crash_exitcode_%d.stdout", exitCode)
	err = os.WriteFile(stdoutFilename, stdout, 0644)
	if err != nil {
		fmt.Printf("[!] Failed to save crash stdout: %v\n", err)
	} else {
		fmt.Printf("[*] Crash stdout saved to %s\n", stdoutFilename)
	}

	stderrFilename := fmt.Sprintf("crashes/crash_exitcode_%d.stderr", exitCode)
	err = os.WriteFile(stderrFilename, stderr, 0644)
	if err != nil {
		fmt.Printf("[!] Failed to save crash stderr: %v\n", err)
	} else {
		fmt.Printf("[*] Crash stderr saved to %s\n", stderrFilename)
	}
}
