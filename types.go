package main

import (
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
)

// Constants
const (
	kenshiAppID = "233860"
	configFile  = "kenshi_loader_config.json"
)

// WorkshopMod represents a mod from Steam Workshop
type WorkshopMod struct {
	ID       string
	Title    string
	Author   string
	Selected bool
}

// InstalledMod represents a mod installed locally
type InstalledMod struct {
	ID       string
	Title    string
	Path     string
	Selected bool
}

// Config holds user configuration
type Config struct {
	ModsPath     string `json:"mods_path"`
	DownloadPath string `json:"download_path"`
}

// Application states
type state int

const (
	stateConfig state = iota
	stateLoading
	stateBrowsing
	stateCheckingSteamCMD
	stateDownloading
	stateComplete
)

// Tab views
type tabView int

const (
	tabBrowse tabView = iota
	tabInstalled
	tabSettings
)

// Model represents the application state
type model struct {
	state          state
	currentTab     tabView
	mods           []WorkshopMod
	installedMods  []InstalledMod
	cursor         int
	page           int
	totalPages     int
	spinner        spinner.Model
	err            error
	downloading    bool
	downloaded     []string
	failed         []string
	width          int
	height         int
	steamcmdPath   string
	loadingMsg     string
	config         Config
	configInput    textinput.Model
	configStep     int
}

// Messages for tea.Cmd
type modsLoadedMsg struct {
	mods []WorkshopMod
	err  error
}

type modDetailsMsg struct {
	modID  string
	title  string
	author string
}

type downloadCompleteMsg struct {
	modID   string
	modName string
	success bool
	err     error
}

type steamcmdCheckMsg struct {
	path string
	err  error
}

type installedModsLoadedMsg struct {
	mods []InstalledMod
}
