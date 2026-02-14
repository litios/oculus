package main

import (
	"fmt"
	"time"

	"github.com/charmbracelet/lipgloss"
)

var art = `
         -0CULU5-           

        =@@@@@@@@@=        
     @@@@%      %@@@@.     
   %@@@@.  +%%%+  .@@@@%   
  *@@@@%  =@@@@@=  %@@@@#  
   =@@@@.  *@@@*  .@@@@+   
     *@@@%      %@@@%      
        :%@@@@@@@@=    
`

// FuzzerUI manages the interactive terminal display
type FuzzerUI struct {
	totalRuns       int
	crashes         int
	edgesDiscovered int
	sourceFile      string
	outputDir       string
	corpusSize      int
	stallCount      int
	lastInput       []byte
	startTime       time.Time
}

// NewFuzzerUI creates a new fuzzer UI
func NewFuzzerUI(sourceFile, outputDir string) *FuzzerUI {
	return &FuzzerUI{
		sourceFile: sourceFile,
		outputDir:  outputDir,
		startTime:  time.Now(),
	}
}

// Update updates the metrics
func (f *FuzzerUI) Update(runs, crashes, edges, corpusSize, stallCount int, lastInput []byte) {
	f.totalRuns = runs
	f.crashes = crashes
	f.edgesDiscovered = edges
	f.corpusSize = corpusSize
	f.stallCount = stallCount
	f.lastInput = lastInput
	f.Render()
}

// Render draws the UI to the terminal
func (f *FuzzerUI) Render() {
	// Simple 3-color palette
	borderColor := lipgloss.Color("#ffa200") // Cyan
	titleColor := lipgloss.Color("201")      // Magenta
	infoColor := lipgloss.Color("226")       // Yellow

	// Styles
	borderStyle := lipgloss.NewStyle().
		BorderForeground(borderColor)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(titleColor)

	infoStyle := lipgloss.NewStyle().
		Foreground(infoColor)

	// Last input section
	inputDisplay := "[ no input yet ]"
	if len(f.lastInput) > 0 {
		inputStr := string(f.lastInput)
		if len(inputStr) > 80 {
			inputStr = inputStr[:80] + "..."
		}
		inputDisplay = inputStr
	}

	// Configuration section
	config := fmt.Sprintf("Source:  %s\nOutput:  %s\nElapsed: %s\n%s\n%s",
		f.sourceFile,
		f.outputDir,
		f.getElapsedTime(),
		titleStyle.Render("Last Input:"),
		infoStyle.Render(inputDisplay))
	// Metrics section
	metrics := fmt.Sprintf("Runs:     %d\nCrashes:  %d\nEdges:    %d\nCorpus:   %d\nStalled:  %d",
		f.totalRuns,
		f.crashes,
		f.edgesDiscovered,
		f.corpusSize,
		f.stallCount,
	)

	// Top section with eye and config
	configBox := borderStyle.
		Border(lipgloss.RoundedBorder()).
		MarginTop(2).
		Padding(1, 2).
		Height(7).
		// Width(49).
		Render(config)

	metricsBox := borderStyle.
		Border(lipgloss.RoundedBorder()).
		Padding(1, 2).
		MarginTop(2).
		// Width(49).
		Render(metrics)

	topRow := lipgloss.JoinHorizontal(lipgloss.Left, art, metricsBox, configBox)

	// Combine all sections
	panel := lipgloss.JoinVertical(
		lipgloss.Center,
		topRow,
	)

	// Clear screen and print
	fmt.Print("\033[H\033[2J")
	fmt.Println(panel)
}

// getElapsedTime returns formatted elapsed time
func (f *FuzzerUI) getElapsedTime() string {
	elapsed := time.Since(f.startTime)
	hours := int(elapsed.Hours())
	minutes := int(elapsed.Minutes()) % 60
	seconds := int(elapsed.Seconds()) % 60

	if hours > 0 {
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	} else if minutes > 0 {
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
	return fmt.Sprintf("%ds", seconds)
}
