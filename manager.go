package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"path"
	"syscall"
)

var CleanupPath string

func HandleCtrlC() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		fmt.Println("\n[!] Received interrupt signal, cleaning up and exiting...")
		err := os.RemoveAll(CleanupPath)
		if err != nil {
			fmt.Println("\n[!] Error cleaning up temporary directory:", err)
		}
		os.Exit(1)
	}()
}

func RunFuzzer(sourceFile string, outputDir string, corpusDir string, totalRuns int, args []string, logPath string) {
	var logger *log.Logger
	if logPath != "" {
		logger = SetupLogger(logPath) // Initialize logger to write to a file
	} else {
		// Send to /dev/null if no log path is provided
		logger = log.New(os.NewFile(0, os.DevNull), "| ", log.LstdFlags|log.Lmsgprefix)
	}
	ui := NewFuzzerUI(sourceFile, outputDir) // Create UI with config info

	// Compile the binary with edge tracking
	binaryPath, err := CompileBinary(sourceFile)
	if err != nil {
		logger.Fatal(err)
		return
	}
	CleanupPath = path.Dir(binaryPath)
	HandleCtrlC()

	// Setup shared memory for coverage tracking
	shmId, bitmap := SetupSHM()
	logger.Printf("Shared memory set up with ID: %d\n", shmId)
	trackerBitmap := make([]byte, BitmapSize)
	CleanBitmap(trackerBitmap)

	// Prepare corpus
	corpusHandler, err := NewCorpusHandlerFromDir(corpusDir)
	if err != nil {
		logger.Fatal(err)
		return
	}

	// Initialize vars for tracking crashes and edges
	crashesFound := 0
	maxEdges := 0
	newPathsFound := 0
	inputData := corpusHandler.GetRandomInput()
	consecutiveNoNewPath := 0

	for currentRun := 0; totalRuns == 0 || currentRun < totalRuns; currentRun++ {
		// Execute the target and get the coverage bitmap
		err, crashErr, stdout, stderr := DoRun(binaryPath, args, inputData, int(shmId))
		if err != nil {
			// Crash or error occurred
			logger.Print(err)
			continue
		}

		// Check if new paths were discovered
		newPath, edges := CheckRunEdges(bitmap, trackerBitmap)

		// If it's not a new path, we can skip crash checking to save time
		// and avoid duplicating crash reports for the same path
		if newPath {
			newPathsFound++
			if crashErr != nil {
				isCrash := CheckForCrash(crashErr, outputDir, inputData, stdout, stderr)
				if isCrash {
					crashesFound++
					logger.Printf("Crash #%d found on run %d!\n", crashesFound, currentRun)
				}
			}
			corpusHandler.AddInterestingInput(inputData)
			consecutiveNoNewPath = 0
		} else {
			consecutiveNoNewPath++
			if consecutiveNoNewPath == 500 {
				inputData = corpusHandler.GetRandomInput()
			}
		}

		inputData = MutateInput(inputData)
		if edges > maxEdges {
			maxEdges = edges
		}

		// Update the UI with current stats: runs, crashes, edges, corpus size, stalled count, last input
		ui.Update(currentRun+1, crashesFound, maxEdges, len(corpusHandler.InterestingInputs), consecutiveNoNewPath, inputData)

		// Clear the run bitmap for the next iteration
		CleanBitmap(bitmap)
	}

}
