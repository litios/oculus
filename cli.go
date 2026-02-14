package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// CLIConfig holds the parsed CLI options
type CLIConfig struct {
	SourceFile    string
	CorpusDir     string
	OutputDir     string
	MaxIterations int
	TimeoutMS     int
	SeedValue     int64
	Verbose       bool
	EnableUI      bool
	BinArgs       []string
	LogPath       string
}

var config CLIConfig

var rootCmd = &cobra.Command{
	Use:   "oculus",
	Short: "Oculus - A coverage-guided fuzzer",
	Long:  "Oculus is a coverage-guided fuzzer.",
}

var fuzzCmd = &cobra.Command{
	Use:   "fuzz",
	Short: "Start fuzzing a target binary",
	Long:  "Compile and fuzz a target source file with coverage tracking.",
	RunE: func(cmd *cobra.Command, args []string) error {
		if config.SourceFile == "" {
			return fmt.Errorf("--source flag is required")
		}

		RunFuzzer(config.SourceFile, config.OutputDir, config.CorpusDir, config.MaxIterations, config.BinArgs, config.LogPath)
		return nil
	},
}

func init() {
	// Fuzz command flags
	fuzzCmd.Flags().StringVarP(&config.SourceFile, "source", "s", "", "Path to the source file to fuzz (required)")
	fuzzCmd.Flags().StringVarP(&config.CorpusDir, "corpus", "c", "", "Path to initial corpus directory")
	fuzzCmd.Flags().StringVarP(&config.OutputDir, "output", "o", "./crashes", "Output directory for crashes and artifacts")
	fuzzCmd.Flags().IntVarP(&config.MaxIterations, "iterations", "i", 0, "Maximum number of fuzzing iterations, 0 for infinite")
	fuzzCmd.Flags().IntVarP(&config.TimeoutMS, "timeout", "t", 5000, "Timeout per execution in milliseconds")
	fuzzCmd.Flags().BoolVarP(&config.Verbose, "verbose", "v", false, "Verbose output")
	fuzzCmd.Flags().StringArrayVarP(&config.BinArgs, "binargs", "a", []string{}, "Arguments to pass to the target binary (can be specified multiple times)")
	fuzzCmd.Flags().StringVarP(&config.LogPath, "log", "l", "", "Path to log file")
	//fuzzCmd.Flags().BoolVarP(&config.EnableUI, "ui", "u", true, "Enable interactive UI")

	rootCmd.AddCommand(fuzzCmd)
}

// Execute runs the CLI
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
