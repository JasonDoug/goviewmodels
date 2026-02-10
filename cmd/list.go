package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/dustin/go-humanize"
	"github.com/spf13/cobra"

	"github.com/JasonDoug/goviewmodels/internal/config"
	"github.com/JasonDoug/goviewmodels/internal/scanner"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List discovered models (non-interactive)",
	RunE:  runList,
}

func runList(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	extraPaths, _ := cmd.Flags().GetStringSlice("paths")

	opts := scanner.ScanOptions{
		ExtraPaths: append(cfg.ExtraPaths, extraPaths...),
		SkipApps:   cfg.SkipApps,
	}

	s := scanner.New(opts)
	result, err := s.Scan()
	if err != nil {
		return err
	}

	if len(result.Models) == 0 {
		fmt.Println("No models found.")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tSIZE\tFORMAT\tQUANT\tVRAM EST.\tCONTEXT\tPARAMS\tSOURCE")
	fmt.Fprintln(w, "----\t----\t------\t-----\t---------\t-------\t------\t------")

	for _, m := range result.Models {
		vram := "N/A"
		if m.VRAMEstimate > 0 {
			vram = fmt.Sprintf("%.1f GB", m.VRAMEstimate)
		}
		ctx := "N/A"
		if m.ContextLength > 0 {
			ctx = humanize.Comma(int64(m.ContextLength))
		}

		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			m.Name,
			humanize.Bytes(uint64(m.FileSize)),
			m.Format,
			m.QuantLabel,
			vram,
			ctx,
			m.ParamCount,
			m.Source,
		)
	}
	w.Flush()

	fmt.Printf("\n%d models found in %s\n", len(result.Models), result.Duration.Round(1e6))
	return nil
}

func init() {
	listCmd.Flags().StringSlice("paths", nil, "Additional directories to scan")
	rootCmd.AddCommand(listCmd)
}
