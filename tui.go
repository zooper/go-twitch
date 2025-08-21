package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Streamer struct {
	Username   string    `json:"username"`
	IsOnline   bool      `json:"is_online"`
	Game       string    `json:"game"`
	Viewers    int       `json:"viewers"`
	LastOnline time.Time `json:"last_online"`
	Title      string    `json:"title"`
}

type model struct {
	streamers    []Streamer
	cursor       int
	selected     map[int]struct{}
	lastUpdated  time.Time
	refreshTimer *time.Timer
	refreshing   bool
	dataCache    map[string]Streamer
}

type tickMsg time.Time

func initialModel() model {
	return model{
		streamers:   []Streamer{},
		selected:    make(map[int]struct{}),
		lastUpdated: time.Now(),
		dataCache:   make(map[string]Streamer),
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		loadStreamersCmd(),
		tickCmd(),
	)
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second*30, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

type refreshStartMsg struct{}

func loadStreamersCmd() tea.Cmd {
	return tea.Batch(
		func() tea.Msg { return refreshStartMsg{} },
		tea.Cmd(func() tea.Msg {
			streamers, err := loadAndUpdateStreamers()
			if err != nil {
				return fmt.Errorf("failed to load streamers: %v", err)
			}
			return streamers
		}),
	)
}

func loadStreamersCmdWithCache(cache map[string]Streamer) tea.Cmd {
	return tea.Batch(
		func() tea.Msg { return refreshStartMsg{} },
		tea.Cmd(func() tea.Msg {
			streamers, err := loadAndUpdateStreamersWithCache(cache)
			if err != nil {
				return fmt.Errorf("failed to load streamers: %v", err)
			}
			return streamers
		}),
	)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.streamers)-1 {
				m.cursor++
			}
		case "g":
			m.cursor = 0
		case "G":
			if len(m.streamers) > 0 {
				m.cursor = len(m.streamers) - 1
			}
		case "r":
			return m, loadStreamersCmdWithCache(m.dataCache)
		case "enter", " ":
			if len(m.streamers) > 0 && m.streamers[m.cursor].IsOnline {
				return m, launchStreamCmd(m.streamers[m.cursor].Username)
			}
		}

	case refreshStartMsg:
		m.refreshing = true

	case []Streamer:
		m.streamers = sortStreamers(msg)
		m.lastUpdated = time.Now()
		m.refreshing = false
		// Update cache
		for _, streamer := range msg {
			m.dataCache[streamer.Username] = streamer
		}

	case tickMsg:
		return m, tea.Batch(
			loadStreamersCmdWithCache(m.dataCache),
			tickCmd(),
		)

	case error:
		// Handle error messages
		return m, nil

	case string:
		// Handle launch messages - could add a status message here
		return m, nil
	}

	return m, nil
}

func (m model) View() string {
	var s strings.Builder

	// Header
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86")).
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		Padding(0, 1)

	s.WriteString(headerStyle.Render("Twitch Stream Monitor"))
	s.WriteString("\n\n")

	// Column headers
	headerRowStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("12"))

	s.WriteString(headerRowStyle.Render(fmt.Sprintf("%-20s %-10s %-25s %-10s %-20s",
		"Username", "Status", "Game", "Viewers", "Last Online")))
	s.WriteString("\n")
	s.WriteString(strings.Repeat("─", 85))
	s.WriteString("\n")

	// Streamers list
	for i, streamer := range m.streamers {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		status := "Offline"
		statusColor := lipgloss.Color("8") // Gray
		if streamer.IsOnline {
			status = "Online"
			statusColor = lipgloss.Color("10") // Green
		}

		statusStyle := lipgloss.NewStyle().Foreground(statusColor)
		cursorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("13")) // Magenta

		lastOnlineStr := "Never"
		if !streamer.LastOnline.IsZero() {
			if streamer.IsOnline {
				lastOnlineStr = "Now"
			} else {
				lastOnlineStr = formatTimeAgo(streamer.LastOnline)
			}
		}

		game := streamer.Game
		if game == "" {
			game = "No category"
		}
		if len(game) > 24 {
			game = game[:21] + "..."
		}

		viewersStr := ""
		if streamer.IsOnline {
			viewersStr = fmt.Sprintf("%d", streamer.Viewers)
		}

		row := fmt.Sprintf("%s %-20s %-10s %-25s %-10s %-20s",
			cursorStyle.Render(cursor),
			streamer.Username,
			statusStyle.Render(status),
			game,
			viewersStr,
			lastOnlineStr,
		)

		if m.cursor == i {
			row = lipgloss.NewStyle().Background(lipgloss.Color("8")).Render(row)
		}

		s.WriteString(row)
		s.WriteString("\n")
	}

	// Footer
	s.WriteString("\n")
	footerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("8")).
		Italic(true)

	statusText := fmt.Sprintf("Last updated: %s", m.lastUpdated.Format("15:04:05"))
	if m.refreshing {
		statusText += " (Refreshing...)"
	}

	s.WriteString(footerStyle.Render(fmt.Sprintf("%s | j/k/↑/↓: navigate, g/G: top/bottom, Enter/Space: launch, 'r': refresh, 'q': quit",
		statusText)))

	return s.String()
}

func formatTimeAgo(t time.Time) string {
	duration := time.Since(t)

	if duration < time.Minute {
		return "Just now"
	} else if duration < time.Hour {
		minutes := int(duration.Minutes())
		return fmt.Sprintf("%dm ago", minutes)
	} else if duration < 24*time.Hour {
		hours := int(duration.Hours())
		return fmt.Sprintf("%dh ago", hours)
	} else {
		days := int(duration.Hours() / 24)
		return fmt.Sprintf("%dd ago", days)
	}
}

func loadAndUpdateStreamers() ([]Streamer, error) {
	// Load existing data (cache in memory to avoid frequent file I/O)
	streamers, err := loadStreamersData()
	if err != nil {
		streamers = make(map[string]Streamer)
	}

	// Get current live streams
	liveStreamers, err := getCurrentLiveStreamers()
	if err != nil {
		return nil, err
	}

	// Update streamers data
	now := time.Now()
	for username, liveData := range liveStreamers {
		if existing, exists := streamers[username]; exists {
			// Update existing streamer
			if !existing.IsOnline && liveData.IsOnline {
				// Was offline, now online - don't update LastOnline
				existing.IsOnline = true
				existing.Game = liveData.Game
				existing.Viewers = liveData.Viewers
				existing.Title = liveData.Title
			} else if existing.IsOnline && !liveData.IsOnline {
				// Was online, now offline - update LastOnline
				existing.IsOnline = false
				existing.LastOnline = now
				existing.Game = ""
				existing.Viewers = 0
				existing.Title = ""
			} else if existing.IsOnline && liveData.IsOnline {
				// Still online - update live data without debug output for performance
				existing.Game = liveData.Game
				existing.Viewers = liveData.Viewers
				existing.Title = liveData.Title
			}
			streamers[username] = existing
		} else {
			// New streamer
			newStreamer := liveData
			if !newStreamer.IsOnline {
				newStreamer.LastOnline = now
			}
			streamers[username] = newStreamer
		}
	}

	// Convert to slice and save
	var result []Streamer
	for _, streamer := range streamers {
		result = append(result, streamer)
	}

	saveStreamersData(streamers)
	return result, nil
}

func loadAndUpdateStreamersWithCache(cache map[string]Streamer) ([]Streamer, error) {
	// Use cache if available, otherwise load from file
	streamers := cache
	if len(streamers) == 0 {
		var err error
		streamers, err = loadStreamersData()
		if err != nil {
			streamers = make(map[string]Streamer)
		}
	}

	// Get current live streams
	liveStreamers, err := getCurrentLiveStreamers()
	if err != nil {
		return nil, err
	}

	// Update streamers data
	now := time.Now()
	for username, liveData := range liveStreamers {
		if existing, exists := streamers[username]; exists {
			// Update existing streamer
			if !existing.IsOnline && liveData.IsOnline {
				// Was offline, now online - don't update LastOnline
				existing.IsOnline = true
				existing.Game = liveData.Game
				existing.Viewers = liveData.Viewers
				existing.Title = liveData.Title
			} else if existing.IsOnline && !liveData.IsOnline {
				// Was online, now offline - update LastOnline
				existing.IsOnline = false
				existing.LastOnline = now
				existing.Game = ""
				existing.Viewers = 0
				existing.Title = ""
			} else if existing.IsOnline && liveData.IsOnline {
				// Still online - update live data without debug output for performance
				existing.Game = liveData.Game
				existing.Viewers = liveData.Viewers
				existing.Title = liveData.Title
			}
			streamers[username] = existing
		} else {
			// New streamer
			newStreamer := liveData
			if !newStreamer.IsOnline {
				newStreamer.LastOnline = now
			}
			streamers[username] = newStreamer
		}
	}

	// Convert to slice
	var result []Streamer
	for _, streamer := range streamers {
		result = append(result, streamer)
	}

	// Save to file less frequently - only on offline/online transitions
	go func() {
		saveStreamersData(streamers)
	}()
	
	return result, nil
}

func loadStreamersData() (map[string]Streamer, error) {
	file, err := os.Open("streamers_data.json")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var streamers map[string]Streamer
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&streamers)
	return streamers, err
}

func saveStreamersData(streamers map[string]Streamer) error {
	file, err := os.Create("streamers_data.json")
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(streamers)
}

func sortStreamers(streamers []Streamer) []Streamer {
	sort.Slice(streamers, func(i, j int) bool {
		// Online streamers first
		if streamers[i].IsOnline != streamers[j].IsOnline {
			return streamers[i].IsOnline
		}
		// Then sort by username alphabetically
		return strings.ToLower(streamers[i].Username) < strings.ToLower(streamers[j].Username)
	})
	return streamers
}

func launchStreamCmd(username string) tea.Cmd {
	return func() tea.Msg {
		url := fmt.Sprintf("https://twitch.tv/%s", username)
		cmd := exec.Command("streamlink", url, "best", "--player", "mpv")

		// Start the command in the background
		err := cmd.Start()
		if err != nil {
			return fmt.Sprintf("Failed to launch stream for %s: %v", username, err)
		}

		return fmt.Sprintf("Launching stream for %s...", username)
	}
}

func runTUI() error {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
