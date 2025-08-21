package main

import (
	"fmt"
	"log"
)

func debugMain() {
	fmt.Println("Testing Twitch API data fetch...")

	// Initialize the client
	if err := initTwitchClient(); err != nil {
		log.Fatal(err)
	}

	// Get current live streamers
	streamers, err := getCurrentLiveStreamers()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d streamers total\n", len(streamers))

	onlineCount := 0
	for username, streamer := range streamers {
		if streamer.IsOnline {
			fmt.Printf("ONLINE: %s - %d viewers - %s\n", username, streamer.Viewers, streamer.Game)
			onlineCount++
		}
	}

	fmt.Printf("Total online: %d\n", onlineCount)
}
