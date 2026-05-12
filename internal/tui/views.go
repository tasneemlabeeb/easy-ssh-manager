package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/tzl/sshkeygen/internal/generator"
)

var (
	brandStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#6366F1")).Bold(true)
	accentStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#8B5CF6")).Bold(true)
	successStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#10B981"))
	warningStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#F59E0B"))
	errorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#EF4444"))
	infoStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#60A5FA"))
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#6B7280"))
	mutedStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#9CA3AF"))

	titleStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#6366F1")).Bold(true).MarginBottom(2)
	subtitleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#9CA3AF")).MarginBottom(1)
	headerStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#8B5CF6")).Bold(true).MarginTop(1).MarginBottom(1)

	boxStyle      = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#374151")).Padding(1, 2).MarginTop(1)

	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#6366F1")).Bold(true).Padding(0, 2).Margin(0, -2)
	normalStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#9CA3AF"))

	keyStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#FBBF24"))
	pathStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#60A5FA"))
	fingerprintStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#6B7280"))
	dividerStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#374151"))
	helpStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#6B7280")).MarginTop(2)
	spinnerStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#8B5CF6"))

	badgeSuccessStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#10B981")).Padding(0, 1).MarginLeft(1)
	badgeWarningStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#1F2937")).Background(lipgloss.Color("#F59E0B")).Padding(0, 1).MarginLeft(1)
	badgeInfoStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#60A5FA")).Padding(0, 1).MarginLeft(1)
	badgeStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("#1F2937")).Background(lipgloss.Color("#9CA3AF")).Padding(0, 1).MarginLeft(1)

	successBoxStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#10B981")).Background(lipgloss.Color("#064E3B")).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#10B981")).Padding(1, 2)
	errorBoxStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#EF4444")).Background(lipgloss.Color("#450A0A")).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#EF4444")).Padding(1, 2)
	infoBoxStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#60A5FA")).Background(lipgloss.Color("#1E3A5F")).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#60A5FA")).Padding(1, 2)
	warningBoxStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#F59E0B")).Background(lipgloss.Color("#451A03")).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#F59E0B")).Padding(1, 2)
)

func (a *App) menuView() string {
	s := titleStyle.Render("╔══════════════════════════════════════╗")
	s += "\n" + titleStyle.Render("║     SSH Key Generator              ║")
	s += "\n" + titleStyle.Render("╚══════════════════════════════════════╝")
	s += "\n\n"

	s += subtitleStyle.Render("Secure key generation made simple")
	s += "\n\n"

	menuItems := []struct {
		text string
		desc string
	}{
		{"Generate New Key", "Create a new SSH key pair"},
		{"List & Manage Keys", "View and manage existing keys"},
		{"Export Keys", "Export in various formats"},
		{"Quit", "Exit the application"},
	}

	for i, item := range menuItems {
		selected := i == a.menuIndex
		prefix := "   "

		if selected {
			s += selectedStyle.Render(fmt.Sprintf("%s%s", prefix, item.text))
			s += " " + warningStyle.Render(item.desc) + "\n"
		} else {
			s += normalStyle.Render(fmt.Sprintf("%s%s", prefix, item.text))
			s += " " + dimStyle.Render(item.desc) + "\n"
		}
	}

	s += "\n" + dividerStyle.Render(strings.Repeat("─", 45))
	s += "\n" + helpStyle.Render("  [Up/Down] Navigate  •  [Enter] Select  •  [q] Quit")

	return s
}

func (a *App) nameView() string {
	s := titleStyle.Render("  Set Key Name  ")
	s += "\n\n"

	s += infoBoxStyle.Render("  Give your key a memorable name")
	s += "\n\n"

	name := a.keyName
	if name == "" {
		name = "id"
	}

	s += boxStyle.Render("  Name: " + keyStyle.Render(name+"_"))
	s += "\n\n"

	s += subtitleStyle.Render("  Suggestions:")
	s += "\n"
	s += dimStyle.Render("    • github-work, gitlab-main")
	s += "\n"
	s += dimStyle.Render("    • server-prod, server-dev")
	s += "\n"
	s += dimStyle.Render("    • laptop-personal, desktop-work")
	s += "\n\n"

	s += dividerStyle.Render(strings.Repeat("─", 45))
	s += "\n" + helpStyle.Render("  [Enter] Continue  •  [Esc] Cancel")

	return s
}

func (a *App) generateView() string {
	s := titleStyle.Render("  Generate SSH Key  ")
	s += "\n"

	s += subtitleStyle.Render("  Key Name: " + keyStyle.Render(a.generator.Comment))
	s += "\n\n"

	if a.isGenerating {
		s += a.progressView()
		return s
	}

	s += a.keyTypeSelector()
	s += "\n"

	s += a.keyInfoCard()
	s += "\n"

	if a.result != nil {
		s += successBoxStyle.Render("  [OK] Key generated and saved successfully!")
		s += "\n\n"

		s += headerStyle.Render("  Public Key:")
		s += "\n" + keyStyle.Render("  " + strings.TrimSpace(string(a.result.PublicKey)))
		s += "\n\n"

		s += headerStyle.Render("  Fingerprint (SHA256):")
		s += "\n" + fingerprintStyle.Render("  " + a.result.Fingerprint)
		s += "\n\n"

		s += headerStyle.Render("  Location:")
		s += "\n" + pathStyle.Render("  " + a.result.Path)
		s += "\n\n"

		s += dividerStyle.Render(strings.Repeat("─", 45))
		s += "\n" + helpStyle.Render("  [Enter] Generate Another  •  [Tab] Cycle Type  •  [Esc] Back")
	} else {
		if a.err != "" {
			s += errorBoxStyle.Render("  [X] " + a.err)
			s += "\n\n"
		}

		s += infoBoxStyle.Render("  Press [Enter] when ready to generate your SSH key")
		s += "\n\n"

		s += dividerStyle.Render(strings.Repeat("─", 45))
		s += "\n" + helpStyle.Render("  [Enter] Generate  •  [Tab/Left/Right] Change Type  •  [Esc] Back")
	}

	return s
}

func (a *App) keyTypeSelector() string {
	var result strings.Builder

	result.WriteString(headerStyle.Render("  Select Key Type:"))
	result.WriteString("\n")
	result.WriteString(dividerStyle.Render(strings.Repeat("─", 45)))
	result.WriteString("\n")

	types := []struct {
		kt     generator.KeyType
		name   string
		desc   string
		badge  lipgloss.Style
		details []string
	}{
		{generator.RSAKey, "RSA", "Maximum compatibility", badgeWarningStyle, []string{"Key Size: 4096 bits", "Use: Legacy systems, older servers"}},
		{generator.Ed25519, "Ed25519", "Modern & recommended", badgeSuccessStyle, []string{"Key Size: 256 bits", "Use: GitHub, GitLab, modern servers"}},
		{generator.ECDSAKey, "ECDSA", "NIST curves", badgeInfoStyle, []string{"Key Size: 256 bits", "Use: Specific server requirements"}},
	}

	for i, t := range types {
		selected := a.generator.Type == t.kt
		prefix := "  ○ "

		if selected {
			prefix = "  ● "
			result.WriteString(selectedStyle.Render(fmt.Sprintf("%s %s", t.name, "")) + t.badge.Render(getBadgeText(t.kt)))
			result.WriteString("  " + warningStyle.Render(t.desc))
		} else {
			result.WriteString(fmt.Sprintf("%s %s", prefix, brandStyle.Render(t.name)))
			result.WriteString(t.badge.Render(getBadgeText(t.kt)))
			result.WriteString("  " + dimStyle.Render(t.desc))
		}
		result.WriteString("\n")

		for _, detail := range t.details {
			if selected {
				result.WriteString("    " + successStyle.Render("▸ ") + dimStyle.Render(detail))
			} else {
				result.WriteString("      " + dimStyle.Render(detail))
			}
			result.WriteString("\n")
		}

		if i < len(types)-1 {
			result.WriteString("    " + dividerStyle.Render("┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄"))
			result.WriteString("\n")
		}
	}

	return result.String()
}

func getBadgeText(kt generator.KeyType) string {
	switch kt {
	case generator.Ed25519:
		return "★ BEST"
	case generator.RSAKey:
		return "LEGACY"
	case generator.ECDSAKey:
		return "SECURE"
	default:
		return ""
	}
}

func (a *App) keyInfoCard() string {
	var result strings.Builder

	result.WriteString("\n")
	result.WriteString(boxStyle.Render("  📊 Key Information"))
	result.WriteString("\n\n")

	algo := "EdDSA"
	bits := "256"
	security := "Excellent"
	format := "OpenSSH"

	switch a.generator.Type {
	case generator.RSAKey:
		algo = "RSA-OAEP"
		bits = "4096"
		security = "Good"
	case generator.Ed25519:
		algo = "EdDSA"
		bits = "256"
		security = "Excellent"
	case generator.ECDSAKey:
		algo = "ECDSA"
		bits = "256"
		security = "Excellent"
	}

	rows := []struct {
		label string
		value string
	}{
		{"Algorithm", algo},
		{"Key Size", bits + " bits"},
		{"Security", security},
		{"Format", format},
	}

	maxLabel := 0
	for _, row := range rows {
		if len(row.label) > maxLabel {
			maxLabel = len(row.label)
		}
	}

	for _, row := range rows {
		padding := strings.Repeat(" ", maxLabel-len(row.label))
		result.WriteString(fmt.Sprintf("    %s%s :  %s\n", row.label, padding, infoStyle.Render(row.value)))
	}

	return result.String()
}

func (a *App) progressView() string {
	frames := []string{"|", "/", "-", "\\"}
	frame := frames[a.progress%len(frames)]

	s := "\n\n"
	s += spinnerStyle.Render(fmt.Sprintf("          %s  Generating %s key...", frame, a.generator.Type))
	s += "\n\n"

	barWidth := 40
	progress := (a.progress % 50) * barWidth / 50
	s += infoStyle.Render("       [" + successStyle.Render(strings.Repeat("#", progress)) + dimStyle.Render(strings.Repeat("-", barWidth-progress)) + "]")
	s += "\n\n"

	s += infoBoxStyle.Render("  Please wait, this may take a moment...")
	s += "\n\n"

	s += helpStyle.Render("  [Esc] Cancel")

	return s
}

func (a *App) keysView() string {
	s := titleStyle.Render("  Managed SSH Keys  ")
	if len(a.keys) > 0 {
		s += badgeStyle.Render(fmt.Sprintf("%d", len(a.keys)))
	}
	s += "\n\n"

	if a.searchQuery != "" {
		s += infoBoxStyle.Render(fmt.Sprintf("  Searching: %s", keyStyle.Render(a.searchQuery+"_")))
		s += "\n\n"
	}

	if len(a.filteredKeys) == 0 {
		s += boxStyle.Render("  No SSH keys found in ~/.ssh")
		s += "\n\n"
		if len(a.keys) == 0 {
			s += infoBoxStyle.Render("  Generate a new key to get started!")
		} else {
			s += warningBoxStyle.Render("  No keys match your search")
		}
		s += "\n\n"
		s += helpStyle.Render("  [/] Search  •  [Esc] Back")
		return s
	}

	for i, key := range a.filteredKeys {
		selected := i == a.current
		icon := ">"

		if selected {
			s += "  " + selectedStyle.Render(fmt.Sprintf("%s %s", icon, key.Comment))
			s += "  " + getKeyBadge(string(key.Type)).Render(string(key.Type)) + "\n"
			s += "    " + pathStyle.Render(key.Path) + "\n"
			s += "    " + fingerprintStyle.Render("Fingerprint: " + key.Fingerprint) + "\n"
		} else {
			s += "  - " + keyStyle.Render(key.Comment)
			s += "  " + getKeyBadge(string(key.Type)).Render(string(key.Type)) + "\n"
			s += "    " + dimStyle.Render(key.Path) + "\n"
		}
		s += "\n"
	}

	s += dividerStyle.Render(strings.Repeat("─", 45))
	s += "\n" + helpStyle.Render("  [/] Search  •  [Enter] Details  •  [d] Delete  •  [u] Upload  •  [Esc] Back")

	return s
}

func getKeyBadge(keyType string) lipgloss.Style {
	switch keyType {
	case "ed25519":
		return badgeSuccessStyle
	case "rsa":
		return badgeWarningStyle
	case "ecdsa":
		return badgeInfoStyle
	default:
		return badgeStyle
	}
}

func (a *App) searchView() string {
	s := titleStyle.Render("  Search Keys  ")
	s += "\n\n"

	s += infoBoxStyle.Render("  Type to search by name, type, or fingerprint")
	s += "\n\n"

	s += boxStyle.Render("  Search: " + keyStyle.Render(a.searchQuery+"_"))
	s += "\n\n"

	if len(a.filteredKeys) > 0 {
		s += successBoxStyle.Render(fmt.Sprintf("  Found %d key(s):", len(a.filteredKeys)))
		s += "\n\n"
		for _, key := range a.filteredKeys {
			s += "    - " + key.Comment + " " + getKeyBadge(string(key.Type)).Render(string(key.Type)) + "\n"
		}
	} else if a.searchQuery != "" {
		s += warningBoxStyle.Render("  No keys match your search")
		s += "\n\n"
	}

	s += dividerStyle.Render(strings.Repeat("─", 45))
	s += "\n" + helpStyle.Render("  [Enter] Done  •  [Backspace] Delete  •  [Esc] Cancel")

	return s
}

func (a *App) detailsView() string {
	if a.current >= len(a.filteredKeys) {
		a.mode = "keys"
		return ""
	}

	key := a.filteredKeys[a.current]

	s := titleStyle.Render("  Key Details  ")
	s += "\n\n"

	s += boxStyle.Render("  " + key.Comment)
	s += "  " + getKeyBadge(string(key.Type)).Render(string(key.Type)) + "\n\n"

	details := []struct {
		label      string
		value      string
		highlight bool
	}{
		{"Type", string(key.Type), false},
		{"Path", key.Path, true},
		{"Fingerprint", key.Fingerprint, false},
	}

	for _, d := range details {
		s += headerStyle.Render("  " + d.label + ":")
		if d.highlight {
			s += "\n" + pathStyle.Render("  " + d.value) + "\n\n"
		} else {
			s += "\n" + fingerprintStyle.Render("  " + d.value) + "\n\n"
		}
	}

	s += headerStyle.Render("  Public Key:")
	s += "\n" + keyStyle.Render("  " + strings.TrimSpace(string(key.PublicKey)))
	s += "\n\n"

	if a.copySuccess {
		s += successBoxStyle.Render("  [OK] Copied to clipboard!")
		s += "\n\n"
	}

	s += dividerStyle.Render(strings.Repeat("─", 45))
	s += "\n" + helpStyle.Render("  [c] Copy  •  [d] Delete  •  [Esc] Back")

	return s
}

func (a *App) uploadView() string {
	s := titleStyle.Render("  Upload to Platform  ")
	s += "\n\n"

	s += infoBoxStyle.Render("  Select a platform to upload your public key")
	s += "\n\n"

	platforms := []struct {
		num   string
		name  string
		badge string
		desc  string
	}{
		{"1", "GitHub", "github-main", "Upload to your GitHub account"},
		{"2", "GitLab", "gitlab-main", "Upload to your GitLab account"},
		{"3", "Bitbucket", "bitbucket-main", "Upload to Bitbucket"},
	}

	for _, p := range platforms {
		s += fmt.Sprintf("  [%s] %s", p.num, keyStyle.Render(p.name))
		s += "  " + badgeStyle.Render(p.badge) + "\n"
		s += "      " + dimStyle.Render(p.desc) + "\n\n"
	}

	if a.err != "" {
		s += errorBoxStyle.Render("  [X] " + a.err)
		s += "\n\n"
	} else {
		s += warningBoxStyle.Render("  Select a key first from the Keys view")
		s += "\n\n"
	}

	s += dividerStyle.Render(strings.Repeat("─", 45))
	s += "\n" + helpStyle.Render("  [1-3] Select Platform  •  [Esc] Back")

	return s
}

func (a *App) exportView() string {
	s := titleStyle.Render("  Export Keys  ")
	s += "\n\n"

	s += infoBoxStyle.Render("  Choose an export format for your key")
	s += "\n\n"

	formats := []struct {
		num  string
		name string
		desc string
	}{
		{"1", "JSON", "Machine-readable for CI/CD pipelines"},
		{"2", "YAML", "For Ansible, Terraform, Kubernetes"},
		{"3", "ENV", "Shell environment variables"},
		{"4", "SSH Config", "Ready-to-use SSH configuration"},
	}

	for _, f := range formats {
		s += fmt.Sprintf("  [%s] %s", f.num, keyStyle.Render(f.name))
		s += "  " + dimStyle.Render(f.desc) + "\n\n"
	}

	s += dividerStyle.Render(strings.Repeat("─", 45))
	s += "\n" + helpStyle.Render("  [Esc] Back")

	return s
}