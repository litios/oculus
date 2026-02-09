package main

import (
	"os"
	"path"
)

func RunFuzzer(sourceFile string, outputDir string, corpusDir string, totalRuns int, args []string) {
	logger := SetupLogger()

	ui := NewFuzzerUI(sourceFile, outputDir) // Create UI with config info

	// Compile the binary with edge tracking
	targetPath, err := CompileBinary(sourceFile)
	if err != nil {
		logger.Fatal(err)
		return
	}
	defer os.RemoveAll(path.Dir(targetPath))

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
		logger.Printf("Run iteration %d with input: %s\n", currentRun, string(inputData))
		err, crashErr, stdout, stderr := DoRun(targetPath, args, inputData, int(shmId))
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

		// Update the UI with current stats: runs, new paths, edges, corpus size, stalled count, last input
		ui.Update(currentRun+1, newPathsFound, maxEdges, len(corpusHandler.InterestingInputs), consecutiveNoNewPath, inputData)

		// Clear the run bitmap for the next iteration
		CleanBitmap(bitmap)
	}

}
