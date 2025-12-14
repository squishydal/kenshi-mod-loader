package main

import (
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// initialModel creates the initial application model
func initialModel() model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF00"))

	ti := textinput.New()
	ti.Placeholder = "Enter path..."
	ti.Focus()
	ti.Width = 60

	// Try to load existing config
	cfg := loadConfig()

	m := model{
		state:       stateConfig,
		currentTab:  tabBrowse,
		mods:        []WorkshopMod{},
		spinner:     s,
		config:      cfg,
		configInput: ti,
		configStep:  0,
		totalPages:  3, // Load 3 pages max initially for performance
	}

	// If config exists, skip to browsing
	if cfg.ModsPath != "" && cfg.DownloadPath != "" {
		m.state = stateBrowsing
	}

	return m
}

// Init initializes the model
func (m model) Init() tea.Cmd {
	if m.state == stateBrowsing {
		return tea.Batch(
			m.spinner.Tick,
			loadInstalledMods(m.config.ModsPath),
			loadModsLazy(),
		)
	}
	return m.spinner.Tick
}

// Update handles messages and updates the model
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		return m.handleKeyPress(msg)

	case spinner.TickMsg:
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case installedModsLoadedMsg:
		m.installedMods = msg.mods
		return m, nil

	case steamcmdCheckMsg:
		return m.handleSteamCMDCheck(msg)

	case modsLoadedMsg:
		return m.handleModsLoaded(msg)

	case modDetailsMsg:
		return m.handleModDetails(msg)

	case downloadCompleteMsg:
		return m.handleDownloadComplete(msg)
	}

	return m, nil
}

// handleKeyPress processes keyboard input
func (m model) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Global quit
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}

	switch m.state {
	case stateConfig:
		return m.handleConfigKeys(msg)
	case stateBrowsing:
		return m.handleBrowsingKeys(msg)
	case stateComplete:
		if msg.String() == "q" || msg.String() == "enter" {
			return m, tea.Quit
		}
	}

	return m, nil
}

// handleConfigKeys handles input during configuration
func (m model) handleConfigKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	if msg.String() == "enter" {
		if m.configStep == 0 {
			m.config.ModsPath = m.configInput.Value()
			m.configInput.SetValue("")
			m.configStep = 1
			return m, nil
		} else if m.configStep == 1 {
			m.config.DownloadPath = m.configInput.Value()
			if m.config.DownloadPath == "" {
				m.config.DownloadPath = "./kenshi_workshop_downloads"
			}
			saveConfig(m.config)
			m.state = stateBrowsing
			return m, tea.Batch(
				loadModsLazy(),
				loadInstalledMods(m.config.ModsPath),
			)
		}
	}

	m.configInput, cmd = m.configInput.Update(msg)
	return m, cmd
}

// handleBrowsingKeys handles input during browsing
func (m model) handleBrowsingKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Tab switching
	if msg.String() == "tab" {
		m.cursor = 0
		m.currentTab = (m.currentTab + 1) % 3
		return m, nil
	}

	// Tab-specific controls
	switch m.currentTab {
	case tabBrowse:
		return m.handleBrowseKeys(msg.String())
	case tabInstalled:
		return m.handleInstalledKeys(msg.String())
	case tabSettings:
		return m.handleSettingsKeys(msg.String())
	}

	return m, nil
}

// handleSteamCMDCheck processes SteamCMD check results
func (m model) handleSteamCMDCheck(msg steamcmdCheckMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.err = msg.err
		m.state = stateComplete
		return m, nil
	}

	m.steamcmdPath = msg.path
	m.state = stateDownloading
	m.downloading = true

	var cmds []tea.Cmd
	for _, mod := range m.mods {
		if mod.Selected {
			cmds = append(cmds, downloadMod(m.steamcmdPath, mod.ID, mod.Title, m.config.DownloadPath))
		}
	}
	return m, tea.Batch(cmds...)
}

// handleModsLoaded processes loaded mods
func (m model) handleModsLoaded(msg modsLoadedMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.err = msg.err
		return m, nil
	}

	m.mods = append(m.mods, msg.mods...)

	// Fetch details for mods that need them
	var cmds []tea.Cmd
	for _, mod := range msg.mods {
		if strings.HasPrefix(mod.Title, "Workshop Mod #") {
			cmds = append(cmds, fetchModDetails(mod.ID))
		}
	}

	if len(cmds) > 0 {
		return m, tea.Batch(cmds...)
	}

	return m, nil
}

// handleModDetails processes fetched mod details
func (m model) handleModDetails(msg modDetailsMsg) (tea.Model, tea.Cmd) {
	if msg.title != "" {
		for i := range m.mods {
			if m.mods[i].ID == msg.modID {
				m.mods[i].Title = msg.title
				if msg.author != "" {
					m.mods[i].Author = msg.author
				}
				break
			}
		}
	}
	return m, nil
}

// handleDownloadComplete processes download completion
func (m model) handleDownloadComplete(msg downloadCompleteMsg) (tea.Model, tea.Cmd) {
	if msg.success {
		m.downloaded = append(m.downloaded, msg.modName)
	} else {
		failMsg := msg.modName
		if msg.err != nil {
			failMsg += ": " + msg.err.Error()
		}
		m.failed = append(m.failed, failMsg)
	}

	// Check if all downloads are complete
	totalSelected := 0
	for _, mod := range m.mods {
		if mod.Selected {
			totalSelected++
		}
	}

	if len(m.downloaded)+len(m.failed) >= totalSelected {
		m.state = stateComplete
		m.downloading = false
	}

	return m, nil
}

// loadModsLazy loads the first page of mods
func loadModsLazy() tea.Cmd {
	return func() tea.Msg {
		mods, err := scrapeWorkshopPage(1)
		return modsLoadedMsg{mods: mods, err: err}
	}
}

// loadMoreMods loads additional pages of mods
func loadMoreMods(page int) tea.Cmd {
	return func() tea.Msg {
		mods, err := scrapeWorkshopPage(page)
		return modsLoadedMsg{mods: mods, err: err}
	}
}
