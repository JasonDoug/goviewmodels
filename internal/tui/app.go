package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/JasonDoug/goviewmodels/internal/config"
	"github.com/JasonDoug/goviewmodels/internal/model"
	"github.com/JasonDoug/goviewmodels/internal/repository"
	"github.com/JasonDoug/goviewmodels/internal/scanner"
)

// ViewState tracks which view is currently active.
type ViewState int

const (
	ViewTable ViewState = iota
	ViewDetail
	ViewHelp
)

// Custom messages.
type scanCompleteMsg struct {
	result *scanner.ScanResult
}

type scanErrorMsg struct {
	err error
}

type linkCompleteMsg struct {
	name string
	err  error
}

// App is the main bubbletea model.
type App struct {
	state    ViewState
	models   []model.ModelInfo
	table    TableModel
	detail   DetailModel
	spinner  spinner.Model
	cfg      *config.Config
	repo     *repository.Repository
	scanOpts scanner.ScanOptions

	width     int
	height    int
	statusMsg string
	scanning  bool
	err       error
}

// NewApp creates the main application.
func NewApp(cfg *config.Config, repo *repository.Repository, models []model.ModelInfo, scanOpts scanner.ScanOptions) *App {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(ColorPrimary)

	return &App{
		state:    ViewTable,
		models:   models,
		table:    NewTableModel(models, 120, 30),
		spinner:  s,
		cfg:      cfg,
		repo:     repo,
		scanOpts: scanOpts,
		statusMsg: fmt.Sprintf("Loaded %d models", len(models)),
	}
}

func (a *App) Init() tea.Cmd {
	return a.spinner.Tick
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.table.SetSize(msg.Width, msg.Height)
		if a.state == ViewDetail {
			a.detail.SetSize(msg.Width, msg.Height)
		}
		return a, nil

	case spinner.TickMsg:
		if a.scanning {
			var cmd tea.Cmd
			a.spinner, cmd = a.spinner.Update(msg)
			cmds = append(cmds, cmd)
		}

	case scanCompleteMsg:
		a.scanning = false
		a.models = msg.result.Models
		if a.repo != nil {
			a.models = a.repo.AnnotateModels(a.models)
		}
		a.table.SetModels(a.models)
		a.statusMsg = fmt.Sprintf("Found %d models across %d apps in %s",
			len(msg.result.Models), len(msg.result.AppsFound), msg.result.Duration.Round(1e6))
		if len(msg.result.Errors) > 0 {
			a.statusMsg += fmt.Sprintf(" (%d errors)", len(msg.result.Errors))
		}
		return a, nil

	case scanErrorMsg:
		a.scanning = false
		a.err = msg.err
		a.statusMsg = fmt.Sprintf("Scan error: %v", msg.err)
		return a, nil

	case linkCompleteMsg:
		if msg.err != nil {
			a.statusMsg = fmt.Sprintf("Link failed: %v", msg.err)
		} else {
			a.statusMsg = fmt.Sprintf("Linked: %s", msg.name)
			// Refresh link annotations.
			if a.repo != nil {
				a.models = a.repo.AnnotateModels(a.models)
				a.table.SetModels(a.models)
			}
		}
		return a, nil

	case tea.KeyMsg:
		return a.handleKey(msg)
	}

	// Update table.
	if a.state == ViewTable {
		var cmd tea.Cmd
		a.table.table, cmd = a.table.table.Update(msg)
		cmds = append(cmds, cmd)
	}

	return a, tea.Batch(cmds...)
}

func (a *App) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch a.state {
	case ViewTable:
		// When the filter input is focused, only intercept Escape to cancel.
		if a.table.table.GetIsFilterInputFocused() {
			if key.Matches(msg, DefaultKeys.Escape) {
				a.table.table = a.table.table.Focused(true)
				return a, nil
			}
			var cmd tea.Cmd
			a.table.table, cmd = a.table.table.Update(msg)
			return a, cmd
		}

		switch {
		case key.Matches(msg, DefaultKeys.Quit):
			return a, tea.Quit

		case key.Matches(msg, DefaultKeys.Enter):
			if m := a.table.SelectedModel(); m != nil {
				a.detail = NewDetailModel(m, a.width, a.height)
				a.state = ViewDetail
				return a, nil
			}

		case key.Matches(msg, DefaultKeys.Scan):
			if !a.scanning {
				a.scanning = true
				a.statusMsg = "Scanning..."
				return a, tea.Batch(a.doScan(), a.spinner.Tick)
			}

		case key.Matches(msg, DefaultKeys.LinkModel):
			if m := a.table.SelectedModel(); m != nil && a.repo != nil {
				return a, a.doLink(m)
			}

		case key.Matches(msg, DefaultKeys.Help):
			a.state = ViewHelp
			return a, nil

		case key.Matches(msg, DefaultKeys.Tab):
			a.table.CycleSortColumn()
			a.statusMsg = a.table.SortLabel()
			return a, nil

		case key.Matches(msg, DefaultKeys.Search):
			a.table.table = a.table.table.Focused(true)
			var cmd tea.Cmd
			a.table.table, cmd = a.table.table.Update(msg)
			return a, cmd

		default:
			var cmd tea.Cmd
			a.table.table, cmd = a.table.table.Update(msg)
			return a, cmd
		}

	case ViewDetail:
		switch {
		case key.Matches(msg, DefaultKeys.Escape):
			a.state = ViewTable
			return a, nil
		case key.Matches(msg, DefaultKeys.Quit):
			return a, tea.Quit
		default:
			cmd := a.detail.Update(msg)
			return a, cmd
		}

	case ViewHelp:
		switch {
		case key.Matches(msg, DefaultKeys.Escape), key.Matches(msg, DefaultKeys.Quit),
			key.Matches(msg, DefaultKeys.Help):
			a.state = ViewTable
			return a, nil
		}
	}

	return a, nil
}

func (a *App) View() string {
	if a.width == 0 {
		return "Loading..."
	}

	switch a.state {
	case ViewTable:
		return a.viewTable()
	case ViewDetail:
		return a.detail.View()
	case ViewHelp:
		return a.viewHelp()
	default:
		return a.viewTable()
	}
}

func (a *App) viewTable() string {
	// Title bar.
	titleBar := StyleTitle.Width(a.width).Render(
		fmt.Sprintf(" goviewmodels  %d models", len(a.models)),
	)

	// Table.
	tableView := a.table.table.View()

	// Status bar.
	status := a.statusMsg
	if a.scanning {
		status = a.spinner.View() + " " + a.statusMsg
	}
	statusBar := StyleStatusBar.Width(a.width).Render(status)

	// Help bar.
	helpBar := helpKeys()

	return lipgloss.JoinVertical(lipgloss.Left,
		titleBar,
		tableView,
		statusBar,
		helpBar,
	)
}

func (a *App) viewHelp() string {
	help := lipgloss.NewStyle().
		Padding(2, 4).
		Width(a.width).
		Render(fmt.Sprintf(`goviewmodels - Local AI Model Library

%s

  j / k / Up / Down   Navigate models
  Enter                View model details
  Esc                  Return to table / Close help
  /                    Filter models by name/format/quant/source
  Tab                  Cycle sort column (toggles ASC/DESC)
  s                    Scan for models
  l                    Link selected model to repository
  v                    Toggle VRAM estimation table (in detail view)
  ?                    Toggle this help screen
  q / Ctrl+C           Quit

%s

  Models are discovered from:
    Ollama, LM Studio, GPT4All, Jan, LocalAI,
    koboldcpp, text-generation-webui, llama.cpp

  Supported formats: GGUF (full metadata), SafeTensors (basic)

  Repository: %s
  Models are hardlinked (or symlinked if cross-device).

%s`,
			StyleDetailSection.Render("  Key Bindings"),
			StyleDetailSection.Render("  About"),
			a.cfg.LibraryDir(),
			StyleHelp.Render("  Press ESC or ? to return"),
		))

	return help
}

func (a *App) doScan() tea.Cmd {
	return func() tea.Msg {
		s := scanner.New(a.scanOpts)
		result, err := s.Scan()
		if err != nil {
			return scanErrorMsg{err: err}
		}
		return scanCompleteMsg{result: result}
	}
}

func (a *App) doLink(m *model.ModelInfo) tea.Cmd {
	return func() tea.Msg {
		err := a.repo.Link(m)
		return linkCompleteMsg{name: m.Name, err: err}
	}
}

// RunTUI launches the bubbletea program.
func RunTUI(cfg *config.Config, repo *repository.Repository, models []model.ModelInfo, scanOpts scanner.ScanOptions) error {
	app := NewApp(cfg, repo, models, scanOpts)
	p := tea.NewProgram(app, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
