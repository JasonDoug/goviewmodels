package cmd

import (
	"fmt"

	"github.com/dustin/go-humanize"
	"github.com/spf13/cobra"

	"github.com/JasonDoug/goviewmodels/internal/config"
	"github.com/JasonDoug/goviewmodels/internal/model"
	"github.com/JasonDoug/goviewmodels/internal/repository"
	"github.com/JasonDoug/goviewmodels/internal/scanner"
)

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Scan for model files and optionally link them to the repository",
	RunE:  runScan,
}

func runScan(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	extraPaths, _ := cmd.Flags().GetStringSlice("paths")
	linkAll, _ := cmd.Flags().GetBool("link")

	opts := scanner.ScanOptions{
		ExtraPaths: append(cfg.ExtraPaths, extraPaths...),
		SkipApps:   cfg.SkipApps,
		ProgressFunc: func(scanned, total int, current string) {
			name := current
			if len(name) > 50 {
				name = "..." + name[len(name)-47:]
			}
			fmt.Printf("\r\033[K  Scanning [%d/%d] %s", scanned, total, name)
		},
	}

	s := scanner.New(opts)
	result, err := s.Scan()
	if err != nil {
		return err
	}

	fmt.Printf("\r\033[K")
	fmt.Printf("\nScan complete in %s\n", result.Duration.Round(1e6))
	fmt.Printf("Found %d models:\n\n", len(result.Models))

	for app, count := range result.AppsFound {
		fmt.Printf("  %-20s %d models\n", app, count)
	}

	if len(result.Errors) > 0 {
		fmt.Printf("\n%d errors encountered:\n", len(result.Errors))
		for _, e := range result.Errors {
			fmt.Printf("  %s: %v\n", e.Path, e.Err)
		}
	}

	fmt.Println()

	// Print model summary.
	var totalSize int64
	for _, m := range result.Models {
		totalSize += m.FileSize
		fmt.Printf("  %-40s %8s  %-10s  %-8s  %s\n",
			truncate(m.Name, 40),
			humanize.Bytes(uint64(m.FileSize)),
			m.Format,
			m.QuantLabel,
			m.Source,
		)
	}
	fmt.Printf("\n  Total: %s across %d models\n", humanize.Bytes(uint64(totalSize)), len(result.Models))

	if linkAll {
		fmt.Println("\nLinking models to repository...")
		repo, err := repository.New(cfg)
		if err != nil {
			return err
		}

		linked := 0
		for i := range result.Models {
			if err := repo.Link(&result.Models[i]); err != nil {
				fmt.Printf("  Warning: %s: %v\n", result.Models[i].Name, err)
			} else {
				linked++
			}
		}
		fmt.Printf("  Linked %d/%d models to %s\n", linked, len(result.Models), cfg.LibraryDir())
	}

	return nil
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func init() {
	scanCmd.Flags().StringSlice("paths", nil, "Additional directories to scan")
	scanCmd.Flags().Bool("link", false, "Link all discovered models to the repository")

	// Suppress unused import warning - these are used above
	_ = model.SourceOllama

	rootCmd.AddCommand(scanCmd)
}
