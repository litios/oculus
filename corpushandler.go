package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"math/rand"
	"os"
	"path/filepath"
)

type CorpusHandler struct {
	// Define fields for the CorpusHandler struct
	InterestingInputs [][]byte
	CorpusDir         string
}

func NewCorpusHandler(baseInput []byte, corpusDir string) *CorpusHandler {
	return &CorpusHandler{
		InterestingInputs: [][]byte{baseInput},
		CorpusDir:         corpusDir,
	}
}

func NewCorpusHandlerFromDir(dirPath string) (*CorpusHandler, error) {
	// Implement logic to read files from the directory and populate interestingInputs
	// For simplicity, this example assumes all files in the directory are valid inputs
	// In a real implementation, you would want to add error handling and filtering
	var inputs [][]byte
	files, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if !file.IsDir() {
			data, err := os.ReadFile(filepath.Join(dirPath, file.Name()))
			if err == nil {
				inputs = append(inputs, data)
			}
		}
	}

	return &CorpusHandler{
		InterestingInputs: inputs,
		CorpusDir:         dirPath,
	}, nil
}

func (c *CorpusHandler) IsInputPresent(input []byte) bool {
	for _, existingInput := range c.InterestingInputs {
		if bytes.Equal(existingInput, input) {
			return true
		}
	}
	return false
}

func (c *CorpusHandler) AddInterestingInput(input []byte) {
	if c.IsInputPresent(input) {
		return
	}
	c.InterestingInputs = append(c.InterestingInputs, input)
	c.SaveInterestingInput(input)
}

func (c *CorpusHandler) GetRandomInput() []byte {
	if len(c.InterestingInputs) == 0 {
		return nil
	}

	// Pick a random input from the corpus
	idx := rand.Intn(len(c.InterestingInputs))
	return c.InterestingInputs[idx]
}

func (c *CorpusHandler) SaveInterestingInput(input []byte) error {
	// Save the interesting input to the output directory with a unique filename from the hash of the input
	hashValue := hashInput(input)
	filename := filepath.Join(c.CorpusDir, hashValue+".bin")
	return os.WriteFile(filename, input, 0600)
}

func hashInput(input []byte) string {
	hasher := sha256.New()
	hasher.Write(input)
	return hex.EncodeToString(hasher.Sum(nil))
}
