package main

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// Color palette - Soft Pastel Purple theme
var (
	colorPurple      = lipgloss.Color("#B4A7D6")
	colorLightPurple = lipgloss.Color("#D4C5F9")
	colorDarkPurple  = lipgloss.Color("#8B7AB8")
	colorAccent      = lipgloss.Color("#E8B4F8")
	colorBackground  = lipgloss.Color("#2D2640")
	colorSuccess     = lipgloss.Color("#98D8C8")
	colorError       = lipgloss.Color("#F7B8C7")
	colorWarning     = lipgloss.Color("#FFD6A5")
	colorText        = lipgloss.Color("#E8DFF5")
	colorSubtle      = lipgloss.Color("#9B8FB8")
)

var (
	// Title styles with decorative borders
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorLightPurple).
			Background(colorDarkPurple).
			Padding(0, 2).
			MarginBottom(1).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorPurple)

	// Subtitle style
	subtitleStyle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Italic(true).
			MarginBottom(1)

	// Selection styles with gradient-like effect
	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(colorDarkPurple).
			Bold(true).
			Padding(0, 1).
			MarginLeft(1)

	normalStyle = lipgloss.NewStyle().
			Foreground(colorText).
			MarginLeft(1)

	// Status styles with icons
	checkedStyle = lipgloss.NewStyle().
			Foreground(colorSuccess).
			Bold(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(colorError).
			Bold(true)

	infoStyle = lipgloss.NewStyle().
			Foreground(colorWarning).
			Italic(true)

	warningStyle = lipgloss.NewStyle().
			Foreground(colorWarning).
			Bold(true)

	// Tab styles with better visual hierarchy
	tabStyle = lipgloss.NewStyle().
			Padding(0, 3).
			Foreground(colorSubtle).
			Border(lipgloss.NormalBorder(), false, false, true, false).
			BorderForeground(colorSubtle)

	activeTabStyle = lipgloss.NewStyle().
			Padding(0, 3).
			Foreground(colorLightPurple).
			Background(colorDarkPurple).
			Bold(true).
			Border(lipgloss.RoundedBorder(), true, true, false, true).
			BorderForeground(colorPurple)

	// Box styles for sections
	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorPurple).
			Padding(1, 2).
			MarginTop(1).
			MarginBottom(1)

	// Header bar style
	headerStyle = lipgloss.NewStyle().
			Background(colorDarkPurple).
			Foreground(colorLightPurple).
			Padding(0, 2).
			Bold(true)

	// Footer style
	footerStyle = lipgloss.NewStyle().
			Foreground(colorSubtle).
			Italic(true).
			MarginTop(1).
			Padding(0, 2)

	// Highlight style for important info
	highlightStyle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true)

	// Dim style for less important info
	dimStyle = lipgloss.NewStyle().
			Foreground(colorSubtle)

	// Badge styles
	badgeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(colorPurple).
			Padding(0, 1).
			Bold(true)

	successBadgeStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFFFFF")).
				Background(colorSuccess).
				Padding(0, 1).
				Bold(true)

	errorBadgeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(colorError).
			Padding(0, 1).
			Bold(true)

	// Progress bar style
	progressStyle = lipgloss.NewStyle().
			Foreground(colorPurple)

	// Input style
	inputStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorPurple).
			Padding(0, 1).
			Foreground(colorText)

	// Section divider
	dividerStyle = lipgloss.NewStyle().
			Foreground(colorSubtle).
			MarginTop(1).
			MarginBottom(1)
)

// Helper functions for styled elements

// RenderDivider creates a decorative divider
func RenderDivider(width int) string {
	if width <= 0 {
		width = 80
	}
	line := lipgloss.NewStyle().
		Foreground(colorPurple).
		Render("─")
	result := ""
	for i := 0; i < width; i++ {
		result += line
	}
	return result
}

// RenderBullet creates a styled bullet point
func RenderBullet(text string, selected bool) string {
	bullet := "◆"
	if selected {
		return checkedStyle.Render(bullet) + " " + text
	}
	return dimStyle.Render(bullet) + " " + text
}

// RenderCheckbox creates a styled checkbox
func RenderCheckbox(checked bool) string {
	if checked {
		return checkedStyle.Render("[✓]")
	}
	return dimStyle.Render("[ ]")
}

// RenderBadge creates a styled badge
func RenderBadge(text string, style lipgloss.Style) string {
	return style.Render(" " + text + " ")
}

// RenderProgressBar creates a visual progress bar
func RenderProgressBar(current, total int, width int) string {
	if total == 0 {
		return ""
	}

	percentage := float64(current) / float64(total)
	filled := int(float64(width) * percentage)

	bar := ""
	for i := 0; i < width; i++ {
		if i < filled {
			bar += progressStyle.Render("█")
		} else {
			bar += dimStyle.Render("░")
		}
	}

	percentText := lipgloss.NewStyle().Bold(true).Render(
		lipgloss.NewStyle().Render(fmt.Sprintf("%d/%d", current, total)),
	)

	return bar + " " + highlightStyle.Render(percentText)
}
