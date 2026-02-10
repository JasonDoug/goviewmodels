package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/dustin/go-humanize"

	"github.com/JasonDoug/goviewmodels/internal/model"
	"github.com/JasonDoug/goviewmodels/internal/scanner"
)

// DetailModel displays detailed model information with scrolling.
type DetailModel struct {
	info     *model.ModelInfo
	viewport viewport.Model
	width    int
	height   int
	showVRAM bool
}

// NewDetailModel creates a detail view for a model.
func NewDetailModel(m *model.ModelInfo, width, height int) DetailModel {
	vp := viewport.New(width, height-2)
	vp.SetContent(renderDetailContent(m, width, false))

	return DetailModel{
		info:     m,
		viewport: vp,
		width:    width,
		height:   height,
	}
}

// Update handles input for the detail view.
func (d *DetailModel) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if keyMsg.String() == "v" {
			d.showVRAM = !d.showVRAM
			d.viewport.SetContent(renderDetailContent(d.info, d.width, d.showVRAM))
			return nil
		}
	}
	d.viewport, cmd = d.viewport.Update(msg)
	return cmd
}

// View renders the detail view.
func (d *DetailModel) View() string {
	header := StyleStatusBar.Width(d.width).Render(
		fmt.Sprintf(" Model Details: %s  [ESC: back | v: vram table | j/k: scroll]", d.info.Name),
	)
	return lipgloss.JoinVertical(lipgloss.Left, header, d.viewport.View())
}

// SetSize updates dimensions.
func (d *DetailModel) SetSize(width, height int) {
	d.width = width
	d.height = height
	d.viewport.Width = width
	d.viewport.Height = height - 2
	d.viewport.SetContent(renderDetailContent(d.info, width, d.showVRAM))
}

func renderDetailContent(m *model.ModelInfo, width int, showVRAM bool) string {
	var b strings.Builder
	maxW := width - 4
	if maxW < 40 {
		maxW = 40
	}

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorPrimary).
		Width(maxW).
		Render(fmt.Sprintf("  %s", m.Name))
	b.WriteString(title + "\n")

	kv := func(key, value string) {
		k := StyleDetailKey.Render(key)
		v := StyleDetailValue.Render(value)
		b.WriteString(fmt.Sprintf("  %s %s\n", k, v))
	}

	section := func(name string) {
		s := StyleDetailSection.Render(fmt.Sprintf("  --- %s ---", name))
		b.WriteString("\n" + s + "\n\n")
	}

	// Overview
	section("Overview")
	kv("File Name:", m.FileName)
	kv("Full Path:", m.FilePath)
	kv("Format:", string(m.Format))
	kv("Source:", string(m.Source))
	kv("File Size:", humanize.Bytes(uint64(m.FileSize)))
	kv("Modified:", m.ModifiedAt.Format("2006-01-02 15:04:05"))

	// Link Status
	linkInfo := string(m.LinkStatus)
	if m.LinkedPath != "" {
		linkInfo += " -> " + m.LinkedPath
	}
	kv("Link Status:", linkInfo)

	// GGUF-specific details
	if g := m.GGUF; g != nil {
		section("Quantization & Performance")
		kv("Quantization:", g.FileType.String())
		kv("Bits/Weight:", fmt.Sprintf("%.2f", g.FileType.BitsPerWeight()))
		kv("Parameters:", m.ParamCount)
		kv("VRAM Estimate:", fmt.Sprintf("%.2f GB", m.VRAMEstimate))
		if g.ContextLength > 0 {
			kv("Context Length:", humanize.Comma(int64(g.ContextLength)))
		}

		section("Architecture")
		kv("Architecture:", g.Architecture)
		if g.EmbeddingLength > 0 {
			kv("Embedding Dim:", humanize.Comma(int64(g.EmbeddingLength)))
		}
		if g.BlockCount > 0 {
			kv("Layers:", fmt.Sprintf("%d", g.BlockCount))
		}
		if g.HeadCount > 0 {
			kv("Attention Heads:", fmt.Sprintf("%d", g.HeadCount))
		}
		if g.HeadCountKV > 0 {
			kv("KV Heads:", fmt.Sprintf("%d", g.HeadCountKV))
		}
		if g.VocabSize > 0 {
			kv("Vocab Size:", humanize.Comma(int64(g.VocabSize)))
		}
		if g.RopeFreqBase > 0 {
			kv("RoPE Freq Base:", fmt.Sprintf("%.0f", g.RopeFreqBase))
		}
		if g.TokenizerModel != "" {
			kv("Tokenizer:", g.TokenizerModel)
		}
		kv("GGUF Version:", fmt.Sprintf("v%d", g.Version))
		kv("Tensor Count:", humanize.Comma(int64(g.TensorCount)))

		// VRAM estimation table (like the screenshot).
		if showVRAM {
			section("VRAM Estimation Table")
			b.WriteString(renderVRAMTable(m, maxW))
		}

		// Raw metadata
		section("Raw Metadata")
		if len(g.RawMetadata) > 0 {
			keys := make([]string, 0, len(g.RawMetadata))
			for k := range g.RawMetadata {
				keys = append(keys, k)
			}
			sort.Strings(keys)

			for _, k := range keys {
				v := g.RawMetadata[k]
				valStr := formatMetaValue(v)
				if len(valStr) > 120 {
					valStr = valStr[:117] + "..."
				}
				kv(k+":", valStr)
			}
		}
	}

	// SafeTensors-specific details
	if st := m.SafeTensors; st != nil {
		section("Tensor Information")
		kv("Tensor Count:", fmt.Sprintf("%d", st.TensorCount))
		kv("Total Elements:", humanize.Comma(st.TotalElements))
		kv("Parameters:", m.ParamCount)
		kv("VRAM Estimate:", fmt.Sprintf("%.2f GB", m.VRAMEstimate))

		if len(st.Dtypes) > 0 {
			kv("Data Types:", strings.Join(st.Dtypes, ", "))
		}

		if len(st.DtypeCounts) > 0 {
			section("Dtype Breakdown")
			for dtype, count := range st.DtypeCounts {
				kv(dtype+":", humanize.Comma(count)+" elements")
			}
		}

		if len(st.CustomMetadata) > 0 {
			section("Custom Metadata")
			for k, v := range st.CustomMetadata {
				display := v
				if len(display) > 120 {
					display = display[:117] + "..."
				}
				kv(k+":", display)
			}
		}
	}

	return b.String()
}

func renderVRAMTable(m *model.ModelInfo, maxWidth int) string {
	rows := scanner.VRAMContextTable(m)
	if len(rows) == 0 {
		return "  Insufficient metadata for VRAM table.\n"
	}

	var b strings.Builder

	// Header
	header := fmt.Sprintf("  %-10s | %-5s | %-7s | %-14s | %-14s | %-14s | %-14s",
		"QUANT", "BPW", "2K", "8K", "16K", "32K", "64K")
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Render(header) + "\n")
	b.WriteString("  " + strings.Repeat("-", min(maxWidth-4, 100)) + "\n")

	for _, row := range rows {
		cols := make([]string, 0, 7)
		cols = append(cols, fmt.Sprintf("%-10s", row.Quant))
		cols = append(cols, fmt.Sprintf("%-5.2f", row.BPW))

		for _, cv := range row.ContextVRAM {
			if cv.Context == 2048 || cv.Context == 8192 || cv.Context == 16384 || cv.Context == 32768 || cv.Context == 65536 {
				cols = append(cols, fmt.Sprintf("%.1f(%.1f,%.1f)",
					cv.Total, cv.Model, cv.KVCache))
			}
		}

		line := "  " + strings.Join(cols, " | ")
		// Color based on total VRAM of first context.
		if len(row.ContextVRAM) > 0 {
			total := row.ContextVRAM[0].Total
			style := StyleSizeSmall
			if total > 24 {
				style = StyleSizeLarge
			} else if total > 8 {
				style = StyleSizeMedium
			}
			line = style.Render(line)
		}
		b.WriteString(line + "\n")
	}

	return b.String()
}

func formatMetaValue(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case bool:
		if val {
			return "true"
		}
		return "false"
	case []any:
		if len(val) == 0 {
			return "[]"
		}
		if len(val) > 5 {
			return fmt.Sprintf("[%v, %v, %v, ... (%d items)]", val[0], val[1], val[2], len(val))
		}
		parts := make([]string, len(val))
		for i, item := range val {
			parts[i] = fmt.Sprintf("%v", item)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case nil:
		return "<nil>"
	default:
		return fmt.Sprintf("%v", val)
	}
}
