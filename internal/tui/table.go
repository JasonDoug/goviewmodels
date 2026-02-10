package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/dustin/go-humanize"
	"github.com/evertras/bubble-table/table"

	"github.com/JasonDoug/goviewmodels/internal/model"
)

const (
	colName    = "name"
	colSize    = "size"
	colSizeRaw = "_size_raw" // hidden: raw bytes for sorting
	colFormat  = "format"
	colQuant   = "quant"
	colVRAM    = "vram"
	colVRAMRaw = "_vram_raw" // hidden: raw float for sorting
	colContext = "context"
	colParams  = "params"
	colSource  = "source"
	colLink    = "link"
	colMeta    = "_meta" // hidden: stores full ModelInfo
)

// sortColumns defines the order to cycle through when pressing Tab.
var sortColumns = []string{colName, colSize, colFormat, colQuant, colVRAM, colContext, colParams, colSource}

// TableModel wraps bubble-table with model data.
type TableModel struct {
	table     table.Model
	models    []model.ModelInfo
	width     int
	height    int
	sortIdx   int
	sortAsc   bool
}

// NewTableModel creates a table with columns and initial data.
func NewTableModel(models []model.ModelInfo, width, height int) TableModel {
	cols := buildColumns(width)
	rows := buildRows(models)

	t := table.New(cols).
		WithRows(rows).
		WithPageSize(height - 5).
		HeaderStyle(StyleTableHeader).
		WithBaseStyle(StyleTableBase).
		HighlightStyle(StyleTableRowSelected).
		Focused(true).
		SortByAsc(colName).
		WithTargetWidth(width).
		WithMissingDataIndicator("N/A")

	return TableModel{
		table:   t,
		models:  models,
		width:   width,
		height:  height,
		sortAsc: true,
	}
}

// SetSize updates the table dimensions.
func (t *TableModel) SetSize(width, height int) {
	t.width = width
	t.height = height
	t.table = t.table.
		WithColumns(buildColumns(width)).
		WithTargetWidth(width).
		WithPageSize(height - 5)
}

// SetModels updates the table data.
func (t *TableModel) SetModels(models []model.ModelInfo) {
	t.models = models
	t.table = t.table.WithRows(buildRows(models))
}

// SelectedModel returns the ModelInfo for the currently highlighted row.
func (t *TableModel) SelectedModel() *model.ModelInfo {
	row := t.table.HighlightedRow()
	if meta, ok := row.Data[colMeta]; ok {
		if mi, ok := meta.(model.ModelInfo); ok {
			return &mi
		}
	}
	return nil
}

// CycleSortColumn advances to the next sort column.
func (t *TableModel) CycleSortColumn() {
	t.sortIdx = (t.sortIdx + 1) % len(sortColumns)
	col := sortColumns[t.sortIdx]

	// Use raw columns for proper numeric sorting.
	sortKey := col
	if col == colSize {
		sortKey = colSizeRaw
	} else if col == colVRAM {
		sortKey = colVRAMRaw
	}

	if t.sortAsc {
		t.table = t.table.SortByAsc(sortKey)
	} else {
		t.table = t.table.SortByDesc(sortKey)
	}
	t.sortAsc = !t.sortAsc
}

// SortLabel returns the current sort state string.
func (t *TableModel) SortLabel() string {
	col := sortColumns[t.sortIdx]
	dir := "ASC"
	if !t.sortAsc {
		dir = "DESC"
	}
	return fmt.Sprintf("Sort: %s %s", strings.ToUpper(col), dir)
}

func buildColumns(totalWidth int) []table.Column {
	// Distribute width proportionally.
	nameW := max(12, int(float64(totalWidth)*0.22))
	sizeW := max(8, int(float64(totalWidth)*0.08))
	fmtW := max(6, int(float64(totalWidth)*0.08))
	quantW := max(8, int(float64(totalWidth)*0.09))
	vramW := max(8, int(float64(totalWidth)*0.09))
	ctxW := max(7, int(float64(totalWidth)*0.08))
	paramW := max(6, int(float64(totalWidth)*0.07))
	srcW := max(8, int(float64(totalWidth)*0.10))
	linkW := max(4, int(float64(totalWidth)*0.06))

	return []table.Column{
		table.NewColumn(colName, "Model Name", nameW).WithFiltered(true),
		table.NewColumn(colSize, "Size", sizeW),
		table.NewColumn(colFormat, "Format", fmtW).WithFiltered(true),
		table.NewColumn(colQuant, "Quant", quantW).WithFiltered(true),
		table.NewColumn(colVRAM, "VRAM Est.", vramW),
		table.NewColumn(colContext, "Context", ctxW),
		table.NewColumn(colParams, "Params", paramW),
		table.NewColumn(colSource, "Source", srcW).WithFiltered(true),
		table.NewColumn(colLink, "Link", linkW),
	}
}

func buildRows(models []model.ModelInfo) []table.Row {
	rows := make([]table.Row, len(models))
	for i, m := range models {
		sizeStr := humanize.Bytes(uint64(m.FileSize))
		vramStr := "N/A"
		vramRaw := 0.0
		if m.VRAMEstimate > 0 {
			vramStr = fmt.Sprintf("%.1f GB", m.VRAMEstimate)
			vramRaw = m.VRAMEstimate
		}
		ctxStr := "N/A"
		if m.ContextLength > 0 {
			ctxStr = humanize.Comma(int64(m.ContextLength))
		}

		linkStr := "No"
		linkStyled := table.NewStyledCell(linkStr, StyleUnlinked)
		if m.LinkStatus == model.LinkHard {
			linkStyled = table.NewStyledCell("Hard", StyleLinked)
		} else if m.LinkStatus == model.LinkSymbolic {
			linkStyled = table.NewStyledCell("Sym", StyleLinked)
		}

		rows[i] = table.NewRow(table.RowData{
			colName:    m.Name,
			colSize:    table.NewStyledCell(sizeStr, SizeStyle(m.FileSize)),
			colSizeRaw: m.FileSize,
			colFormat:  string(m.Format),
			colQuant:   m.QuantLabel,
			colVRAM:    table.NewStyledCell(vramStr, vramStyle(m.VRAMEstimate)),
			colVRAMRaw: vramRaw,
			colContext: ctxStr,
			colParams:  m.ParamCount,
			colSource:  string(m.Source),
			colLink:    linkStyled,
			colMeta:    m,
		})
	}
	return rows
}

func vramStyle(vramGB float64) lipgloss.Style {
	switch {
	case vramGB > 24:
		return StyleSizeLarge
	case vramGB > 8:
		return StyleSizeMedium
	default:
		return StyleSizeSmall
	}
}
