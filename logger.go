package main

import (
	"log"
	"os"
)

func SetupLogger(outputPath string) *log.Logger {
	outputFile, err := os.OpenFile(outputPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		log.Fatal(err)
	}
	return log.New(outputFile, "| ", log.LstdFlags|log.Lmsgprefix)
}
