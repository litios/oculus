package main

import (
	"fmt"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// FuzzerUI manages the interactive terminal display
type FuzzerUI struct {
	totalRuns       int
	newPaths        int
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
func (f *FuzzerUI) Update(runs, paths, edges, corpusSize, stallCount int, lastInput []byte) {
	f.totalRuns = runs
	f.newPaths = paths
	f.edgesDiscovered = edges
	f.corpusSize = corpusSize
	f.stallCount = stallCount
	f.lastInput = lastInput
	f.Render()
}

// Render draws the UI to the terminal
func (f *FuzzerUI) Render() {
	// Simple 3-color palette
	borderColor := lipgloss.Color("51") // Cyan
	titleColor := lipgloss.Color("201") // Magenta
	infoColor := lipgloss.Color("226")  // Yellow

	// Styles
	borderStyle := lipgloss.NewStyle().
		BorderForeground(borderColor)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(titleColor)

	infoStyle := lipgloss.NewStyle().
		Foreground(infoColor)

	// ASCII Art Eye
	eye := `
    ╭─────────────╮
    │  ◉ ⬤ ◉  │
    │  ◯ ◯ ◯  │
    ╰─────────────╯
    `

	// Configuration section
	config := fmt.Sprintf("Source:  %s\nOutput:  %s\nElapsed: %s",
		f.sourceFile,
		f.outputDir,
		f.getElapsedTime(),
	)

	// Metrics section
	metrics := fmt.Sprintf("Runs:     %d\nPaths:    %d\nEdges:    %d\nCorpus:   %d\nStalled:  %d",
		f.totalRuns,
		f.newPaths,
		f.edgesDiscovered,
		f.corpusSize,
		f.stallCount,
	)

	// Top section with eye and config
	configBox := borderStyle.
		Border(lipgloss.RoundedBorder()).
		Padding(1, 2).
		Render(config)

	metricsBox := borderStyle.
		Border(lipgloss.RoundedBorder()).
		Padding(1, 2).
		Render(metrics)

	topRow := lipgloss.JoinHorizontal(lipgloss.Top, eye, configBox, metricsBox)

	// Last input section
	inputDisplay := "[ no input yet ]"
	if len(f.lastInput) > 0 {
		inputStr := string(f.lastInput)
		if len(inputStr) > 80 {
			inputStr = inputStr[:80] + "..."
		}
		inputDisplay = inputStr
	}

	inputBox := borderStyle.
		Border(lipgloss.RoundedBorder()).
		Padding(1, 2).
		Width(100).
		Render(fmt.Sprintf("%s\n%s",
			titleStyle.Render("Last Input:"),
			infoStyle.Render(inputDisplay),
		))

	// Combine all sections
	panel := lipgloss.JoinVertical(
		lipgloss.Center,
		topRow,
		"",
		inputBox,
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
