package main

import tea "github.com/charmbracelet/bubbletea"

// handleBrowseKeys handles keyboard input for the Browse tab
func (m model) handleBrowseKeys(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "q":
		return m, tea.Quit

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}

	case "down", "j":
		if m.cursor < len(m.mods)-1 {
			m.cursor++
		}

	case "pgup":
		m.cursor -= 10
		if m.cursor < 0 {
			m.cursor = 0
		}

	case "pgdown":
		m.cursor += 10
		if m.cursor >= len(m.mods) {
			m.cursor = len(m.mods) - 1
		}

	case " ":
		if m.cursor < len(m.mods) {
			m.mods[m.cursor].Selected = !m.mods[m.cursor].Selected
		}

	case "a":
		// Select all
		for i := range m.mods {
			m.mods[i].Selected = true
		}

	case "d":
		// Deselect all
		for i := range m.mods {
			m.mods[i].Selected = false
		}

	case "l":
		// Load more mods
		if m.page < m.totalPages {
			m.page++
			m.loadingMsg = "Loading more mods..."
			return m, loadMoreMods(m.page)
		}

	case "enter":
		selectedCount := 0
		for _, mod := range m.mods {
			if mod.Selected {
				selectedCount++
			}
		}
		if selectedCount > 0 {
			m.state = stateCheckingSteamCMD
			return m, checkSteamCMD()
		}
	}

	return m, nil
}

// handleInstalledKeys handles keyboard input for the Installed Mods tab
func (m model) handleInstalledKeys(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "q":
		return m, tea.Quit

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}

	case "down", "j":
		if m.cursor < len(m.installedMods)-1 {
			m.cursor++
		}

	case "pgup":
		m.cursor -= 10
		if m.cursor < 0 {
			m.cursor = 0
		}

	case "pgdown":
		m.cursor += 10
		if m.cursor >= len(m.installedMods) {
			m.cursor = len(m.installedMods) - 1
		}

	case "r":
		// Refresh installed mods list
		return m, loadInstalledMods(m.config.ModsPath)
	}

	return m, nil
}

// handleSettingsKeys handles keyboard input for the Settings tab
func (m model) handleSettingsKeys(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "q":
		return m, tea.Quit

	case "r":
		// Reset configuration
		m.config = Config{}
		saveConfig(m.config)
		m.state = stateConfig
		m.configStep = 0
		m.configInput.SetValue("")
		return m, nil
	}

	return m, nil
}
