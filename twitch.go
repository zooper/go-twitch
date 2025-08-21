package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/nicklaw5/helix/v2"
)

var twitchClient *helix.Client

func initTwitchClient() error {
	ClientID := os.Getenv("twitchClientID")
	ClientSecret := os.Getenv("twitchClientSecret")
	
	if ClientID == "" || ClientSecret == "" {
		return fmt.Errorf("twitchClientID and twitchClientSecret environment variables must be set")
	}
	
	client, err := helix.NewClient(&helix.Options{
		ClientID:     ClientID,
		ClientSecret: ClientSecret,
	})
	if err != nil {
		return err
	}
	
	resp, err := client.RequestAppAccessToken([]string{"user:read:email"})
	if err != nil {
		return err
	}
	
	client.SetAppAccessToken(resp.Data.AccessToken)
	twitchClient = client
	return nil
}

func getUserLogins() ([]string, error) {
	file, err := os.Open("users.txt")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var userLogins []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		username := strings.TrimSpace(scanner.Text())
		if username != "" {
			userLogins = append(userLogins, username)
		}
	}
	
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	
	return userLogins, nil
}

func getCurrentLiveStreamers() (map[string]Streamer, error) {
	if twitchClient == nil {
		if err := initTwitchClient(); err != nil {
			return nil, err
		}
	}
	
	userLogins, err := getUserLogins()
	if err != nil {
		return nil, err
	}

	streamers := make(map[string]Streamer)
	
	// Initialize all users as offline
	for _, username := range userLogins {
		streamers[username] = Streamer{
			Username: username,
			IsOnline: false,
		}
	}

	// Get live streams
	stream, err := twitchClient.GetStreams(&helix.StreamsParams{
		UserLogins: userLogins,
	})
	if err != nil {
		return nil, err
	}

	// Update online streamers
	for _, s := range stream.Data.Streams {
		streamers[s.UserLogin] = Streamer{
			Username: s.UserLogin,
			IsOnline: true,
			Game:     s.GameName,
			Viewers:  s.ViewerCount,
			Title:    s.Title,
		}
	}

	return streamers, nil
}

func writeToFile(streamers []Streamer) error {
	var msg strings.Builder
	liveStreamers := make([]string, 0)
	
	for _, streamer := range streamers {
		if streamer.IsOnline {
			liveStreamers = append(liveStreamers, streamer.Username)
		}
	}
	
	if len(liveStreamers) == 0 {
		msg.WriteString("=== Currently no live streams ===")
	} else {
		for _, username := range liveStreamers {
			msg.WriteString(fmt.Sprintf("%s\n", username))
		}
	}

	f, err := os.Create("/home/jonsson/.local/bin/twitchlist.txt")
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.WriteString(msg.String())
	return err
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "tui" {
		// Run TUI mode
		if err := runTUI(); err != nil {
			log.Fatal(err)
		}
		return
	}

	// Original CLI mode
	if err := initTwitchClient(); err != nil {
		log.Fatal(err)
	}

	streamers, err := getCurrentLiveStreamers()
	if err != nil {
		log.Fatal(err)
	}

	// Convert map to slice for writeToFile
	var streamersList []Streamer
	for _, streamer := range streamers {
		streamersList = append(streamersList, streamer)
	}

	if err := writeToFile(streamersList); err != nil {
		log.Fatal(err)
	}
}
