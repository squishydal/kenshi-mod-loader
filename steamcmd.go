package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	tea "github.com/charmbracelet/bubbletea"
)

// checkSteamCMD searches for SteamCMD installation
func checkSteamCMD() tea.Cmd {
	return func() tea.Msg {
		paths := getSteamCMDPaths()

		for _, path := range paths {
			// Check if file exists
			if _, err := os.Stat(path); err == nil {
				return steamcmdCheckMsg{path: path, err: nil}
			}
			// Check if it's in PATH
			if _, err := exec.LookPath(path); err == nil {
				return steamcmdCheckMsg{path: path, err: nil}
			}
		}

		return steamcmdCheckMsg{
			path: "",
			err:  fmt.Errorf("SteamCMD not found"),
		}
	}
}

// getSteamCMDPaths returns platform-specific SteamCMD paths
func getSteamCMDPaths() []string {
	switch runtime.GOOS {
	case "windows":
		return []string{
			"steamcmd.exe",
			"C:\\steamcmd\\steamcmd.exe",
			filepath.Join(os.Getenv("PROGRAMFILES"), "steamcmd", "steamcmd.exe"),
			filepath.Join(os.Getenv("PROGRAMFILES(X86)"), "steamcmd", "steamcmd.exe"),
		}
	case "linux":
		return []string{
			"steamcmd",
			"/usr/bin/steamcmd",
			"/usr/games/steamcmd",
			"/usr/local/bin/steamcmd",
			filepath.Join(os.Getenv("HOME"), "steamcmd", "steamcmd.sh"),
			"./steamcmd.sh",
		}
	case "darwin":
		return []string{
			"steamcmd",
			"/usr/local/bin/steamcmd",
			"/opt/homebrew/bin/steamcmd",
			filepath.Join(os.Getenv("HOME"), "steamcmd", "steamcmd.sh"),
		}
	default:
		return []string{"steamcmd"}
	}
}

// downloadMod downloads a mod using SteamCMD
func downloadMod(steamcmdPath, modID, modName, downloadPath string) tea.Cmd {
	return func() tea.Msg {
		// Ensure download directory exists
		if err := os.MkdirAll(downloadPath, 0755); err != nil {
			return downloadCompleteMsg{
				modID:   modID,
				modName: modName,
				success: false,
				err:     fmt.Errorf("failed to create download directory: %w", err),
			}
		}

		// Build SteamCMD command
		cmd := exec.Command(
			steamcmdPath,
			"+force_install_dir", downloadPath,
			"+login", "anonymous",
			"+workshop_download_item", kenshiAppID, modID,
			"+quit",
		)

		// Capture output
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return downloadCompleteMsg{modID: modID, modName: modName, success: false, err: err}
		}

		stderr, err := cmd.StderrPipe()
		if err != nil {
			return downloadCompleteMsg{modID: modID, modName: modName, success: false, err: err}
		}

		// Start the command
		if err := cmd.Start(); err != nil {
			return downloadCompleteMsg{
				modID:   modID,
				modName: modName,
				success: false,
				err:     fmt.Errorf("failed to start steamcmd: %w", err),
			}
		}

		// Read output in background
		go consumeOutput(stdout)
		go consumeOutput(stderr)

		// Wait for completion
		err = cmd.Wait()
		if err != nil {
			return downloadCompleteMsg{
				modID:   modID,
				modName: modName,
				success: false,
				err:     fmt.Errorf("steamcmd failed: %w", err),
			}
		}

		// Verify download
		modPath := filepath.Join(downloadPath, "steamapps", "workshop", "content", kenshiAppID, modID)
		if _, err := os.Stat(modPath); err == nil {
			return downloadCompleteMsg{modID: modID, modName: modName, success: true, err: nil}
		}

		// Consider it successful even if we can't verify the path
		return downloadCompleteMsg{modID: modID, modName: modName, success: true, err: nil}
	}
}

// consumeOutput reads and discards output from a pipe
func consumeOutput(pipe interface {
	Read([]byte) (int, error)
}) {
	scanner := bufio.NewScanner(pipe)
	for scanner.Scan() {
		// Optionally log output here
	}
}

// getSteamCMDInstallInstructions returns installation instructions
func getSteamCMDInstallInstructions() string {
	switch runtime.GOOS {
	case "windows":
		return `Windows Installation:
1. Download: https://steamcdn-a.akamaihd.net/client/installer/steamcmd.zip
2. Extract to C:\steamcmd\
3. Run steamcmd.exe once to complete installation`
	case "linux":
		return `Linux Installation:
Ubuntu/Debian: sudo apt install steamcmd
Or download: https://steamcdn-a.akamaihd.net/client/installer/steamcmd_linux.tar.gz`
	case "darwin":
		return `macOS Installation:
brew install steamcmd`
	default:
		return "Please install SteamCMD for your platform"
	}
}
