package main

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// scrapeWorkshopPage fetches mods from a Steam Workshop page
func scrapeWorkshopPage(page int) ([]WorkshopMod, error) {
	workshopURL := fmt.Sprintf(
		"https://steamcommunity.com/workshop/browse/?appid=%s&browsesort=trend&section=readytouseitems&actualsort=trend&p=%d&days=-1",
		kenshiAppID, page,
	)

	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("GET", workshopURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers to mimic a browser
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch page: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return parseWorkshopHTML(string(body))
}

// parseWorkshopHTML extracts mod information from HTML
func parseWorkshopHTML(html string) ([]WorkshopMod, error) {
	// Extract mod IDs from links
	linkPattern := regexp.MustCompile(`filedetails/\?id=(\d+)`)
	linkMatches := linkPattern.FindAllStringSubmatch(html, -1)

	if len(linkMatches) == 0 {
		return nil, fmt.Errorf("no mods found on page")
	}

	var mods []WorkshopMod
	seenIDs := make(map[string]bool)

	for _, match := range linkMatches {
		if len(match) < 2 {
			continue
		}

		modID := match[1]
		if seenIDs[modID] {
			continue
		}
		seenIDs[modID] = true

		// Try to extract title from embedded JSON data
		title := extractTitleFromHTML(html, modID)
		if title == "" {
			title = fmt.Sprintf("Workshop Mod #%s", modID)
		}

		mods = append(mods, WorkshopMod{
			ID:     modID,
			Title:  title,
			Author: "Unknown",
		})

		// Limit to 30 mods per page
		if len(mods) >= 30 {
			break
		}
	}

	return mods, nil
}

// extractTitleFromHTML tries to find mod title in page HTML
func extractTitleFromHTML(html, modID string) string {
	// Pattern 1: Look for JSON data embedded in the page
	titlePattern := regexp.MustCompile(`"title":"([^"]+)"[^}]*"publishedfileid":"` + modID + `"`)
	if match := titlePattern.FindStringSubmatch(html); len(match) > 1 {
		title := match[1]
		// Unescape common HTML entities
		title = strings.ReplaceAll(title, `\/`, "/")
		title = strings.ReplaceAll(title, `\u0027`, "'")
		title = strings.ReplaceAll(title, `\u0026`, "&")
		title = strings.ReplaceAll(title, `\u003c`, "<")
		title = strings.ReplaceAll(title, `\u003e`, ">")
		return strings.TrimSpace(title)
	}

	return ""
}

// fetchModDetails fetches detailed information for a specific mod
func fetchModDetails(modID string) tea.Cmd {
	return func() tea.Msg {
		detailsURL := fmt.Sprintf("https://steamcommunity.com/sharedfiles/filedetails/?id=%s", modID)

		client := &http.Client{Timeout: 10 * time.Second}
		req, err := http.NewRequest("GET", detailsURL, nil)
		if err != nil {
			return modDetailsMsg{modID: modID, title: "", author: ""}
		}

		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

		resp, err := client.Do(req)
		if err != nil {
			return modDetailsMsg{modID: modID, title: "", author: ""}
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return modDetailsMsg{modID: modID, title: "", author: ""}
		}

		html := string(body)
		title := extractModTitle(html)
		author := extractModAuthor(html)

		return modDetailsMsg{
			modID:  modID,
			title:  title,
			author: author,
		}
	}
}

// extractModTitle extracts mod title from detail page
func extractModTitle(html string) string {
	// Try multiple patterns
	patterns := []string{
		`<div class="workshopItemTitle">([^<]+)</div>`,
		`<meta property="og:title" content="([^"]+)"`,
		`<title>([^<]+)</title>`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		if match := re.FindStringSubmatch(html); len(match) > 1 {
			title := strings.TrimSpace(match[1])
			// Clean up common prefixes
			title = strings.TrimPrefix(title, "Steam Workshop::")
			title = strings.TrimPrefix(title, "Steam Community :: ")
			return title
		}
	}

	return ""
}

// extractModAuthor extracts mod author from detail page
func extractModAuthor(html string) string {
	patterns := []string{
		`<div class="friendBlockContent">([^<]+)</div>`,
		`<a[^>]*class="[^"]*friendBlockLinkOverlay[^"]*"[^>]*>([^<]+)</a>`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		if match := re.FindStringSubmatch(html); len(match) > 1 {
			return strings.TrimSpace(match[1])
		}
	}

	return "Unknown"
}
