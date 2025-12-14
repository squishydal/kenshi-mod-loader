package main

import (
	"fmt"
	"strings"
)

// View renders the current view
func (m model) View() string {
	switch m.state {
	case stateConfig:
		return m.renderConfig()
	case stateLoading:
		return m.renderLoading()
	case stateCheckingSteamCMD:
		return m.renderCheckingSteamCMD()
	case stateBrowsing:
		return m.renderTabs()
	case stateDownloading:
		return m.renderDownloading()
	case stateComplete:
		return m.renderComplete()
	}
	return ""
}

// renderConfig renders the configuration screen
func (m model) renderConfig() string {
	var s strings.Builder

	// Header
	s.WriteString("\n")
	s.WriteString(titleStyle.Render("✨ Kenshi Mod Loader ✨"))
	s.WriteString("\n\n")
	s.WriteString(subtitleStyle.Render("Initial Setup"))
	s.WriteString("\n\n")

	// Instructions box
	instructions := ""
	if m.configStep == 0 {
		instructions += highlightStyle.Render("📁 Step 1: Mods Directory") + "\n\n"
		instructions += normalStyle.Render("Enter the path to your Kenshi mods folder:\n\n")
		instructions += dimStyle.Render("Example paths:") + "\n"
		instructions += dimStyle.Render("  • Windows: C:\\Steam\\steamapps\\workshop\\content\\233860") + "\n"
		instructions += dimStyle.Render("  • Linux: ~/.steam/steam/steamapps/workshop/content/233860") + "\n"
		instructions += dimStyle.Render("  • macOS: ~/Library/Application Support/Steam/steamapps/workshop/content/233860") + "\n"
	} else {
		instructions += highlightStyle.Render("⬇️ Step 2: Download Directory") + "\n\n"
		instructions += normalStyle.Render("Where should new mods be downloaded?\n\n")
		instructions += dimStyle.Render("Press Enter for default: ./kenshi_workshop_downloads") + "\n"
	}

	s.WriteString(boxStyle.Render(instructions))
	s.WriteString("\n\n")

	// Input field
	s.WriteString(inputStyle.Render(m.configInput.View()))
	s.WriteString("\n\n")

	// Footer
	s.WriteString(footerStyle.Render("Press Enter to continue • Ctrl+C to quit"))

	return s.String()
}

// renderLoading renders the loading screen
func (m model) renderLoading() string {
	var s strings.Builder

	s.WriteString("\n\n")
	s.WriteString(boxStyle.Render(
		m.spinner.View() + "  " + highlightStyle.Render(m.loadingMsg),
	))
	s.WriteString("\n\n")

	return s.String()
}

// renderCheckingSteamCMD renders the SteamCMD check screen
func (m model) renderCheckingSteamCMD() string {
	var s strings.Builder

	s.WriteString("\n\n")
	s.WriteString(boxStyle.Render(
		m.spinner.View() + "  " + highlightStyle.Render("Checking for SteamCMD installation..."),
	))
	s.WriteString("\n\n")

	return s.String()
}

// renderTabs renders the main tabbed interface
func (m model) renderTabs() string {
	var s strings.Builder

	// Header with app title
	s.WriteString("\n")
	s.WriteString(titleStyle.Render("✨ Kenshi Mod Loader ✨"))
	s.WriteString("\n\n")

	// Render tab headers
	tabs := []string{"🔍 Browse Workshop", "📦 Installed Mods", "⚙️ Settings"}
	var tabBar strings.Builder
	for i, tab := range tabs {
		if tabView(i) == m.currentTab {
			tabBar.WriteString(activeTabStyle.Render(tab))
		} else {
			tabBar.WriteString(tabStyle.Render(tab))
		}
	}

	s.WriteString(tabBar.String())
	s.WriteString("\n")
	s.WriteString(RenderDivider(80))
	s.WriteString("\n\n")

	// Help text
	helpText := dimStyle.Render("TAB: Switch tabs • Q: Quit • Ctrl+C: Exit")
	s.WriteString(helpText)
	s.WriteString("\n\n")

	// Render tab content
	switch m.currentTab {
	case tabBrowse:
		s.WriteString(m.renderBrowseTab())
	case tabInstalled:
		s.WriteString(m.renderInstalledTab())
	case tabSettings:
		s.WriteString(m.renderSettingsTab())
	}

	return s.String()
}

// renderBrowseTab renders the Browse Workshop tab
func (m model) renderBrowseTab() string {
	var s strings.Builder

	// Stats header
	statsText := fmt.Sprintf("Loaded %s mods from %s pages",
		highlightStyle.Render(fmt.Sprintf("%d", len(m.mods))),
		highlightStyle.Render(fmt.Sprintf("%d", m.page)),
	)
	if m.page < m.totalPages {
		statsText += dimStyle.Render(" • Press ") + highlightStyle.Render("L") + dimStyle.Render(" to load more")
	}
	s.WriteString(statsText)
	s.WriteString("\n")

	// Controls
	controls := dimStyle.Render("↑↓: Navigate • ") +
		highlightStyle.Render("SPACE") + dimStyle.Render(": Select • ") +
		highlightStyle.Render("A") + dimStyle.Render(": Select All • ") +
		highlightStyle.Render("D") + dimStyle.Render(": Deselect All • ") +
		highlightStyle.Render("ENTER") + dimStyle.Render(": Download")
	s.WriteString(controls)
	s.WriteString("\n\n")

	// Selection counter
	selectedCount := 0
	for _, mod := range m.mods {
		if mod.Selected {
			selectedCount++
		}
	}
	if selectedCount > 0 {
		badge := RenderBadge(fmt.Sprintf("✓ %d Selected", selectedCount), successBadgeStyle)
		s.WriteString(badge)
		s.WriteString("\n\n")
	}

	// Mod list
	s.WriteString(m.renderModList(m.mods, m.cursor))

	return s.String()
}

// renderInstalledTab renders the Installed Mods tab
func (m model) renderInstalledTab() string {
	var s strings.Builder

	// Header with count
	header := fmt.Sprintf("Found %s installed mods",
		highlightStyle.Render(fmt.Sprintf("%d", len(m.installedMods))),
	)
	s.WriteString(header)
	s.WriteString("\n")

	// Controls
	controls := dimStyle.Render("↑↓: Navigate • PgUp/PgDn: Fast scroll • ") +
		highlightStyle.Render("R") + dimStyle.Render(": Refresh")
	s.WriteString(controls)
	s.WriteString("\n\n")

	if len(m.installedMods) == 0 {
		// Empty state
		emptyBox := "📭 " + warningStyle.Render("No mods found") + "\n\n" +
			normalStyle.Render("Location: ") + dimStyle.Render(m.config.ModsPath) + "\n\n" +
			dimStyle.Render("Make sure the path points to your Kenshi workshop folder.")
		s.WriteString(boxStyle.Render(emptyBox))
		return s.String()
	}

	// Installed mods list
	start, end := m.calculateVisibleRange(len(m.installedMods))

	for i := start; i < end && i < len(m.installedMods); i++ {
		mod := m.installedMods[i]

		cursor := "  "
		if m.cursor == i {
			cursor = "▶ "
		}

		line := cursor + "📦 " + mod.Title
		if mod.ID != "" {
			line += " " + dimStyle.Render(fmt.Sprintf("(ID: %s)", mod.ID))
		}

		if m.cursor == i {
			s.WriteString(selectedStyle.Render(line))
		} else {
			s.WriteString(normalStyle.Render(line))
		}
		s.WriteString("\n")
	}

	return s.String()
}

// renderSettingsTab renders the Settings tab
func (m model) renderSettingsTab() string {
	var s strings.Builder

	s.WriteString(highlightStyle.Render("⚙️ Configuration"))
	s.WriteString("\n")
	s.WriteString(dimStyle.Render("Press ") + highlightStyle.Render("R") + dimStyle.Render(" to reset configuration"))
	s.WriteString("\n\n")

	// Settings box
	settingsContent := ""

	settingsContent += highlightStyle.Render("📁 Mods Directory") + "\n"
	settingsContent += normalStyle.Render(m.config.ModsPath) + "\n\n"

	settingsContent += highlightStyle.Render("⬇️ Download Directory") + "\n"
	settingsContent += normalStyle.Render(m.config.DownloadPath) + "\n\n"

	settingsContent += highlightStyle.Render("💾 Configuration File") + "\n"
	settingsContent += dimStyle.Render(configFile)

	s.WriteString(boxStyle.Render(settingsContent))
	s.WriteString("\n\n")

	s.WriteString(footerStyle.Render("Press R to reconfigure paths"))

	return s.String()
}

// renderDownloading renders the download progress screen
func (m model) renderDownloading() string {
	var s strings.Builder

	s.WriteString("\n")
	s.WriteString(titleStyle.Render("⬇️ Downloading Mods"))
	s.WriteString("\n\n")

	// Progress info
	totalSelected := 0
	for _, mod := range m.mods {
		if mod.Selected {
			totalSelected++
		}
	}

	completed := len(m.downloaded) + len(m.failed)
	s.WriteString(subtitleStyle.Render("Please wait, this may take several minutes..."))
	s.WriteString("\n\n")

	// Progress bar
	if totalSelected > 0 {
		progressBar := RenderProgressBar(completed, totalSelected, 40)
		s.WriteString(progressBar)
		s.WriteString("\n\n")
	}

	s.WriteString(RenderDivider(80))
	s.WriteString("\n\n")

	// Download status for each mod
	for _, mod := range m.mods {
		if !mod.Selected {
			continue
		}

		downloaded := false
		failed := false
		failMsg := ""

		for _, name := range m.downloaded {
			if name == mod.Title {
				downloaded = true
				break
			}
		}

		for _, info := range m.failed {
			if strings.Contains(info, mod.Title) {
				failed = true
				failMsg = info
				break
			}
		}

		if downloaded {
			s.WriteString(checkedStyle.Render("  ✓ "))
			s.WriteString(normalStyle.Render(mod.Title))
			s.WriteString("\n")
		} else if failed {
			s.WriteString(errorStyle.Render("  ✗ "))
			s.WriteString(errorStyle.Render(failMsg))
			s.WriteString("\n")
		} else {
			s.WriteString(m.spinner.View() + " ")
			s.WriteString(highlightStyle.Render(mod.Title))
			s.WriteString(" " + dimStyle.Render(fmt.Sprintf("(ID: %s)", mod.ID)))
			s.WriteString("\n")
		}
	}

	return s.String()
}

// renderComplete renders the completion screen
func (m model) renderComplete() string {
	if m.err != nil {
		return m.renderError()
	}

	var s strings.Builder

	s.WriteString("\n")
	s.WriteString(titleStyle.Render("✅ Download Complete!"))
	s.WriteString("\n\n")

	if len(m.downloaded) > 0 {
		// Success summary
		badge := RenderBadge(fmt.Sprintf("✓ %d Mods", len(m.downloaded)), successBadgeStyle)
		s.WriteString(badge)
		s.WriteString("\n\n")

		// Success list
		successBox := ""
		for _, name := range m.downloaded {
			successBox += checkedStyle.Render("  ✓ ") + normalStyle.Render(name) + "\n"
		}
		s.WriteString(boxStyle.Render(successBox))
		s.WriteString("\n")

		// Location info
		s.WriteString(dimStyle.Render("📁 Location: "))
		s.WriteString(highlightStyle.Render(m.config.DownloadPath))
		s.WriteString("\n\n")
	}

	if len(m.failed) > 0 {
		// Failure summary
		badge := RenderBadge(fmt.Sprintf("✗ %d Failed", len(m.failed)), errorBadgeStyle)
		s.WriteString(badge)
		s.WriteString("\n\n")

		// Failure list
		failBox := ""
		for _, info := range m.failed {
			failBox += errorStyle.Render("  ✗ ") + normalStyle.Render(info) + "\n"
		}
		s.WriteString(boxStyle.Render(failBox))
		s.WriteString("\n\n")
	}

	s.WriteString(footerStyle.Render("Press Q or Enter to exit"))

	return s.String()
}

// renderError renders an error screen
func (m model) renderError() string {
	var s strings.Builder

	s.WriteString("\n")
	s.WriteString(titleStyle.Render("❌ Error"))
	s.WriteString("\n\n")

	// Error message
	errorBox := errorStyle.Render("⚠️ " + m.err.Error())
	s.WriteString(boxStyle.Render(errorBox))
	s.WriteString("\n\n")

	// Special handling for SteamCMD errors
	if strings.Contains(m.err.Error(), "SteamCMD not found") {
		s.WriteString(highlightStyle.Render("📦 SteamCMD Installation Instructions"))
		s.WriteString("\n\n")

		instructions := getSteamCMDInstallInstructions()
		s.WriteString(boxStyle.Render(normalStyle.Render(instructions)))
		s.WriteString("\n\n")
	}

	s.WriteString(footerStyle.Render("Press Q to exit"))

	return s.String()
}

// renderModList renders a list of workshop mods
func (m model) renderModList(mods []WorkshopMod, cursor int) string {
	var s strings.Builder
	start, end := m.calculateVisibleRange(len(mods))

	for i := start; i < end && i < len(mods); i++ {
		mod := mods[i]

		cursorMark := "  "
		if cursor == i {
			cursorMark = "▶ "
		}

		checkbox := RenderCheckbox(mod.Selected)

		// Format mod title
		modTitle := mod.Title
		if len(modTitle) > 60 {
			modTitle = modTitle[:57] + "..."
		}

		line := cursorMark + checkbox + " " + modTitle + " " +
			dimStyle.Render(fmt.Sprintf("(ID: %s)", mod.ID))

		if cursor == i {
			s.WriteString(selectedStyle.Render(line))
		} else {
			s.WriteString(normalStyle.Render(line))
		}
		s.WriteString("\n")
	}

	return s.String()
}

// calculateVisibleRange calculates which items should be visible
func (m model) calculateVisibleRange(totalItems int) (start, end int) {
	start = 0
	end = totalItems

	if m.height > 0 {
		maxVisible := m.height - 18
		if maxVisible < 5 {
			maxVisible = 5
		}

		if m.cursor >= maxVisible {
			start = m.cursor - maxVisible + 1
		}
		if end > start+maxVisible {
			end = start + maxVisible
		}
	}

	return start, end
}
