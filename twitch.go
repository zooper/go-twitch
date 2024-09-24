package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/nicklaw5/helix/v2"
)

func main() {
	ClientID := os.Getenv("twitchClientID")
	ClientSecret := os.Getenv("twitchClientSecret")
	client, err := helix.NewClient(&helix.Options{
		ClientID:     ClientID,
		ClientSecret: ClientSecret,
	})
	if err != nil {
		log.Println(err)
	}
	resp, err := client.RequestAppAccessToken([]string{"user:read:email"})
	if err != nil {
		// handle error
		log.Println(err)
	}
	// Set the access token on the client
	client.SetAppAccessToken(resp.Data.AccessToken)
	// Read the users from file

	file, err := os.Open("users.txt")
	defer file.Close()
	if err != nil {
		log.Fatal(err)
	}

	var userLogins []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		userLogins = append(userLogins, scanner.Text())
	}
	// Use the userLogins slice in the GetStreams function
	stream, err := client.GetStreams(&helix.StreamsParams{
		UserLogins: userLogins,
	})
	if err != nil {
		log.Fatal(err)
	}

	// Iterate over all the users online
	var msg strings.Builder
	if len(stream.Data.Streams) == 0 {
		msg.WriteString(fmt.Sprint("=== Currently no live streams ==="))
	} else {
		for i := range stream.Data.Streams {
			var Title string = stream.Data.Streams[i].Title
			var UserLogin string = stream.Data.Streams[i].UserLogin
			var GameName string = stream.Data.Streams[i].GameName
			// var ViewerCount int = stream.Data.Streams[i].ViewerCount
			check_user(UserLogin, GameName, Title)
			// msg.WriteString(fmt.Sprintf("%s # is streaming %s %s for %d users.\n", UserLogin, GameName, Title, ViewerCount))
			msg.WriteString(fmt.Sprintf("%s\n", UserLogin))
		}
	}
	// Open file and write the current online streamers to file
	// Needs to happen after the check_user() function. Else the file will be truncated by the os.Create and
	// the file will therefore always be empty when the comparsion starts
	f, err := os.Create("/Users/jonsson/.local/bin/twitchlist.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	write, err := f.WriteString(msg.String())
	_ = write
	if err != nil {
		log.Fatal(err)
	}
}

// Let's check if the user went online since last run
func check_user(UserLogin string, GameName string, Title string) {
	userList, err := os.ReadFile("/Users/jonsson/.local/bin/twitchlist.txt")
	if err != nil {
		log.Fatal(err)
	}
	if strings.Contains(string(userList), UserLogin) {
		// fmt.Println("User", user, " online since before. User exists in file")
		// This block is not  really needed now
	} else {
		var notifyMsg strings.Builder
		// telegram(UserLogin, GameName, Title)
		notifyMsg.WriteString(fmt.Sprintf("%s just went online", UserLogin))
	}
}
