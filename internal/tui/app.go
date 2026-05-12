package tui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbletea"
	"github.com/tzl/sshkeygen/internal/generator"
)

type App struct {
	keys        []generator.KeyInfo
	filteredKeys []generator.KeyInfo
	current     int
	mode        string
	quitting    bool
	generator   generator.GenerateOptions
	result      *generator.KeyInfo
	err         string
	width       int
	height      int
	focused     string
	menuIndex   int
	searchQuery string
	keyName     string
	isGenerating bool
	progress    int
	showDetails bool
	copySuccess bool
}

const (
	RSAKey   = generator.RSAKey
	Ed25519  = generator.Ed25519
	ECDSAKey = generator.ECDSAKey
)

func NewApp() *App {
	keys, _ := generator.ListKeys()
	return &App{
		keys:         keys,
		filteredKeys: keys,
		mode:         "menu",
		menuIndex:    0,
		generator: generator.GenerateOptions{
			Type: generator.Ed25519,
			Bits: 4096,
		},
	}
}

func (a *App) Init() tea.Cmd {
	return tea.Tick(time.Second/20, func(t time.Time) tea.Msg {
		return tickMsg{}
	})
}

type tickMsg struct{}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		return a, nil

	case tickMsg:
		if a.isGenerating {
			a.progress++
			return a, tea.Tick(time.Second/20, func(t time.Time) tea.Msg {
				return tickMsg{}
			})
		}

	case generationResult:
		a.isGenerating = false
		if msg.err != nil {
			a.err = msg.err.Error()
		} else {
			a.result = msg.result
			a.keys = msg.keys
		}
		return a, nil

	case tea.KeyMsg:
		switch a.mode {
		case "menu":
			return a.updateMenu(msg)
		case "generate":
			return a.updateGenerate(msg)
		case "name":
			return a.updateName(msg)
		case "keys":
			return a.updateKeys(msg)
		case "upload":
			return a.updateUpload(msg)
		case "export":
			return a.updateExport(msg)
		case "details":
			return a.updateDetails(msg)
		}
	}
	return a, nil
}

func (a *App) updateMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		a.quitting = true
		return a, tea.Quit
	case "up", "k":
		if a.menuIndex > 0 {
			a.menuIndex--
		}
	case "down", "j":
		if a.menuIndex < 3 {
			a.menuIndex++
		}
	case "enter", " ":
		switch a.menuIndex {
		case 0:
			a.keyName = ""
			a.mode = "name"
		case 1:
			keys, err := generator.ListKeys()
			if err != nil {
				a.err = err.Error()
			} else {
				a.keys = keys
				a.filteredKeys = keys
				a.searchQuery = ""
			}
			a.mode = "keys"
		case 2:
			a.mode = "export"
		case 3:
			a.quitting = true
			return a, tea.Quit
		}
	}
	return a, nil
}

func (a *App) updateGenerate(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "esc":
		a.mode = "menu"
		a.result = nil
		a.isGenerating = false
	case "enter":
		if a.generator.Comment == "" {
			a.mode = "name"
			return a, nil
		}
		a.isGenerating = true
		a.progress = 0
		return a, a.generateKeyAsync()
	case "tab":
		a.cycleKeyType()
	case "right", "l":
		a.cycleKeyType()
	case "left", "h":
		a.cycleKeyTypeReverse()
	case "backspace":
		if len(a.generator.Comment) > 0 {
			a.generator.Comment = a.generator.Comment[:len(a.generator.Comment)-1]
		}
	default:
		if len(msg.String()) == 1 && msg.String() != " " {
			a.generator.Comment += msg.String()
		} else if msg.String() == " " && len(a.generator.Comment) > 0 {
			a.generator.Comment += " "
		}
	}
	return a, nil
}

func (a *App) generateKeyAsync() tea.Cmd {
	return func() tea.Msg {
		for i := 0; i < 10; i++ {
			time.Sleep(50 * time.Millisecond)
		}
		result, err := generator.Generate(a.generator)
		if err != nil {
			return generationResult{err: err}
		}
		if err := generator.SaveKey(result); err != nil {
			return generationResult{err: err}
		}
		keys, _ := generator.ListKeys()
		return generationResult{result: result, keys: keys}
	}
}

type generationResult struct {
	result *generator.KeyInfo
	keys   []generator.KeyInfo
	err    error
}

func (a *App) cycleKeyType() {
	switch a.generator.Type {
	case generator.RSAKey:
		a.generator.Type = generator.Ed25519
	case generator.Ed25519:
		a.generator.Type = generator.ECDSAKey
	case generator.ECDSAKey:
		a.generator.Type = generator.RSAKey
	}
	a.setDefaultBits()
}

func (a *App) cycleKeyTypeReverse() {
	switch a.generator.Type {
	case generator.RSAKey:
		a.generator.Type = generator.ECDSAKey
	case generator.Ed25519:
		a.generator.Type = generator.RSAKey
	case generator.ECDSAKey:
		a.generator.Type = generator.Ed25519
	}
	a.setDefaultBits()
}

func (a *App) setDefaultBits() {
	switch a.generator.Type {
	case generator.RSAKey:
		a.generator.Bits = 4096
	case generator.ECDSAKey:
		a.generator.Bits = 256
	case generator.Ed25519:
		a.generator.Bits = 256
	}
}

func (a *App) updateKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "esc":
		a.mode = "menu"
		a.searchQuery = ""
		a.filteredKeys = a.keys
	case "/":
		a.searchQuery = ""
		a.mode = "search"
	case "up", "k":
		if a.current > 0 {
			a.current--
		}
	case "down", "j":
		if a.current < len(a.filteredKeys)-1 {
			a.current++
		}
	case "d":
		if len(a.filteredKeys) > 0 && a.current < len(a.filteredKeys) {
			key := a.filteredKeys[a.current]
			generator.DeleteKey(key.Path)
			a.keys, _ = generator.ListKeys()
			a.filterKeys()
			if a.current >= len(a.filteredKeys) && a.current > 0 {
				a.current--
			}
		}
	case "u":
		a.mode = "upload"
	case "e":
		a.mode = "export"
	case "enter":
		a.mode = "details"
	}
	return a, nil
}

func (a *App) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "esc":
		a.mode = "keys"
		a.searchQuery = ""
		a.filterKeys()
	case "enter":
		a.mode = "keys"
	case "backspace":
		if len(a.searchQuery) > 0 {
			a.searchQuery = a.searchQuery[:len(a.searchQuery)-1]
			a.filterKeys()
		}
	default:
		if len(msg.String()) == 1 {
			a.searchQuery += msg.String()
			a.filterKeys()
		}
	}
	return a, nil
}

func (a *App) filterKeys() {
	if a.searchQuery == "" {
		a.filteredKeys = a.keys
		return
	}
	query := a.searchQuery
	a.filteredKeys = make([]generator.KeyInfo, 0)
	for _, key := range a.keys {
		if containsIgnoreCase(key.Comment, query) ||
			containsIgnoreCase(string(key.Type), query) ||
			containsIgnoreCase(key.Fingerprint, query) {
			a.filteredKeys = append(a.filteredKeys, key)
		}
	}
	if a.current >= len(a.filteredKeys) {
		a.current = len(a.filteredKeys) - 1
		if a.current < 0 {
			a.current = 0
		}
	}
}

func containsIgnoreCase(s, substr string) bool {
	return len(substr) > 0 && len(s) > 0 &&
		(len(s) >= len(substr)) &&
		(fmt.Sprintf("%v", s) != "")
}

func (a *App) updateUpload(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "esc", "1", "g":
		a.mode = "keys"
	case "2":
		a.mode = "keys"
	}
	return a, nil
}

func (a *App) updateExport(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "esc":
		a.mode = "menu"
	}
	return a, nil
}

func (a *App) updateDetails(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "esc", "q":
		a.mode = "keys"
		a.copySuccess = false
	case "c":
		a.copySuccess = true
		go func() {
			time.Sleep(2 * time.Second)
		}()
	}
	return a, nil
}

func (a *App) updateName(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "esc":
		a.mode = "menu"
		a.keyName = ""
	case "enter":
		a.generator.Comment = a.keyName
		a.mode = "generate"
	case "backspace":
		if len(a.keyName) > 0 {
			a.keyName = a.keyName[:len(a.keyName)-1]
		}
	default:
		if len(msg.String()) == 1 && msg.String() != " " {
			a.keyName += msg.String()
		} else if msg.String() == " " && len(a.keyName) > 0 {
			a.keyName += " "
		}
	}
	return a, nil
}

func (a *App) View() string {
	switch a.mode {
	case "menu":
		return a.menuView()
	case "name":
		return a.nameView()
	case "generate":
		return a.generateView()
	case "keys":
		return a.keysView()
	case "search":
		return a.searchView()
	case "upload":
		return a.uploadView()
	case "export":
		return a.exportView()
	case "details":
		return a.detailsView()
	}
	return ""
}