package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/JasonDoug/goviewmodels/internal/config"
	"github.com/JasonDoug/goviewmodels/internal/model"
	"github.com/JasonDoug/goviewmodels/internal/repository"
	"github.com/JasonDoug/goviewmodels/internal/scanner"
	"github.com/JasonDoug/goviewmodels/internal/tui"
)

var rootCmd = &cobra.Command{
	Use:   "goviewmodels",
	Short: "Browse and manage local AI model files",
	Long: `goviewmodels discovers local AI model files (GGUF, SafeTensors) across
multiple AI applications (Ollama, LM Studio, GPT4All, Jan, etc.) and provides
a centralized TUI viewer with metadata inspection and a hardlink-based
repository for unified model management.`,
	RunE: runRoot,
}

func runRoot(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	extraPaths, _ := cmd.Flags().GetStringSlice("paths")
	cfg.ExtraPaths = append(cfg.ExtraPaths, extraPaths...)

	skipApps, _ := cmd.Flags().GetStringSlice("skip")
	for _, s := range skipApps {
		cfg.SkipApps = append(cfg.SkipApps, model.SourceApp(s))
	}

	repo, err := repository.New(cfg)
	if err != nil {
		return fmt.Errorf("repository: %w", err)
	}

	scanOpts := scanner.ScanOptions{
		ExtraPaths:  cfg.ExtraPaths,
		SkipApps:    cfg.SkipApps,
		Concurrency: cfg.Concurrency,
	}

	// Initial scan.
	s := scanner.New(scanOpts)
	result, err := s.Scan()

	var models []model.ModelInfo
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: initial scan failed: %v\n", err)
	} else {
		models = result.Models
		models = repo.AnnotateModels(models)
	}

	return tui.RunTUI(cfg, repo, models, scanOpts)
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringSlice("paths", nil, "Additional directories to scan for models")
	rootCmd.PersistentFlags().StringSlice("skip", nil, "AI apps to skip (e.g., ollama,lm-studio)")
}
