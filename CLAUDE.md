# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Twitch stream monitoring application written in Go that tracks the online status of streamers from a watchlist. It has two operational modes:

1. **CLI Mode**: Checks stream status and writes results to a file at `/home/jonsson/.local/bin/twitchlist.txt`
2. **TUI Mode**: Interactive terminal UI with real-time updates, stream launching via streamlink/mpv

## Architecture

### Core Components

- **twitch.go**: Main application logic, Twitch API integration, CLI mode entry point
- **tui.go**: Terminal UI implementation using Bubbletea framework, handles interactive mode
- **users.txt**: Configuration file containing monitored streamer usernames (one per line)
- **streamers_data.json**: Persistent state tracking streamer history and last-seen times
- **run.sh / twitch-tui**: Shell scripts that set environment variables and launch the application

### Key Data Structures

- `Streamer` struct: Contains username, online status, game, viewer count, last online timestamp, and stream title
- TUI model: Manages cursor position, selection state, refresh timers, and display formatting

### External Dependencies

- **github.com/nicklaw5/helix/v2**: Twitch API client library
- **github.com/charmbracelet/bubbletea**: TUI framework for terminal interfaces
- **github.com/charmbracelet/lipgloss**: Styling and layout for terminal UI
- **streamlink + mpv**: External tools for launching streams (invoked via exec.Command)

## Development Commands

### Building the Application
```bash
go build -o twitch .
```

### Running the Application

**CLI Mode (default):**
```bash
export twitchClientID="your_client_id"
export twitchClientSecret="your_client_secret" 
./twitch
```

**TUI Mode:**
```bash
export twitchClientID="your_client_id"
export twitchClientSecret="your_client_secret"
./twitch tui
```

**Using convenience scripts:**
```bash
./run.sh          # CLI mode
./twitch-tui      # TUI mode
```

### Dependencies Management
```bash
go mod tidy       # Clean up dependencies
go mod download   # Download dependencies
```

## Configuration

### Environment Variables
- `twitchClientID`: Twitch application client ID (required)
- `twitchClientSecret`: Twitch application client secret (required)

### Configuration Files
- **users.txt**: List of Twitch usernames to monitor (one per line)
- **streamers_data.json**: Auto-generated persistent state (do not edit manually)

## Key Behaviors

### Data Persistence
- Stream history is maintained in `streamers_data.json` to track when streamers were last online
- Viewer count changes are logged to stdout for debugging
- CLI mode writes live streamer list to `/home/jonsson/.local/bin/twitchlist.txt`

### TUI Features
- Auto-refresh every 60 seconds
- Vim-style navigation (j/k, g/G)
- Stream launching with Enter/Space (requires streamlink and mpv)
- Online streamers sorted first, then alphabetically by username

### API Integration
- Uses Twitch Helix API with app access token
- Batch requests for all monitored streamers
- Handles offline/online state transitions with timestamp tracking