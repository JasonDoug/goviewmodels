package tui

import "github.com/charmbracelet/bubbles/key"

// KeyMap defines all key bindings for the application.
type KeyMap struct {
	Up        key.Binding
	Down      key.Binding
	Enter     key.Binding
	Escape    key.Binding
	Quit      key.Binding
	Scan      key.Binding
	Refresh   key.Binding
	Search    key.Binding
	Sort      key.Binding
	Help      key.Binding
	LinkModel key.Binding
	PageUp    key.Binding
	PageDown  key.Binding
	Tab       key.Binding
	VRAMTable key.Binding
}

// DefaultKeys defines the default key bindings.
var DefaultKeys = KeyMap{
	Up:        key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("up/k", "up")),
	Down:      key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("dn/j", "down")),
	Enter:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "details")),
	Escape:    key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
	Quit:      key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	Scan:      key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "scan")),
	Refresh:   key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
	Search:    key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
	Sort:      key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "sort")),
	Help:      key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
	LinkModel: key.NewBinding(key.WithKeys("l"), key.WithHelp("l", "link")),
	PageUp:    key.NewBinding(key.WithKeys("pgup", "ctrl+u"), key.WithHelp("pgup", "page up")),
	PageDown:  key.NewBinding(key.WithKeys("pgdown", "ctrl+d"), key.WithHelp("pgdn", "page down")),
	Tab:       key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next sort")),
	VRAMTable: key.NewBinding(key.WithKeys("v"), key.WithHelp("v", "vram table")),
}

func helpKeys() string {
	return StyleHelp.Render(
		"j/k:nav  enter:detail  /:filter  tab:sort  s:scan  l:link  v:vram  q:quit  ?:help",
	)
}
