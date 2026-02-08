package main

import "os"

func Run(sourceFile string) {
	logger := SetupLogger()
	// Step 1: Compile the binary with edge tracking
	dir, err := CompileBinary(sourceFile)
	if err != nil {
		logger.Fatal(err)
		return
	}
	defer os.RemoveAll(dir)

	// Step 2: Setup shared memory for coverage tracking
	shmId, bitmap := SetupSHM()
	logger.Printf("Shared memory set up with ID: %d\n", shmId)
	trackerBitmap := make([]byte, BitmapSize)
	CleanBitmap(trackerBitmap)

	// Step 3: Run the target binary with some input
	targetPath := dir + "/binfuzz"
	args := []string{}
	inputData := []byte("AAAAAAAAAA")

	for i := 0; i < 100; i++ {
		// Step 4: Execute the target and get the coverage bitmap
		logger.Printf("Run iteration %d with input: %s\n", i, string(inputData))
		err := DoRun(targetPath, args, inputData, int(shmId))
		if err != nil {
			// Crash or error occurred
			logger.Print(err)
		}

		// Step 5: Check if new paths were discovered
		if IsNewPath(bitmap, trackerBitmap) {
			println("New path discovered!")
		} else {
			println("No new paths.")
		}

		// Step 6: Clear the run bitmap for the next iteration
		CleanBitmap(bitmap)

		// Step 7: Modify inputData for next run
		if i%2 == 0 {
			inputData = Mutate(inputData)
		} else {
			inputData = ByteSwap(inputData)
		}
	}

}
