package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	//"github.com/martinlindhe/notify"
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
	stream, err := client.GetStreams(&helix.StreamsParams{
		UserLogins: []string{
			"Deltiasgaming",
			"HarmlessChicken",
			"KalleHallden",
			"LuckyGhost",
			"Miekii",
			"Squirrel",
			"bashbunni",
			"bethesda",
			"burkeblack",
			"c3rb3ru5d3d53c",
			"christitustech",
			"cmgriffing",
			"cohhcarnage",
			"curlhacker",
			"fengrush",
			"gandork8000",
			"hitch",
			"j0kerzz",
			"jfavignano",
			"jupiterbroadcasting",
			"lastmiles",
			"roxkstar74",
			"rw_grim",
			"rwxrob",
			"sacriel",
			"stapelberg",
			"teej_dv",
			"theprimeagen",
			"togglebit",
			"totoritko",
			"tsoding",
		},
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
			var ViewerCount int = stream.Data.Streams[i].ViewerCount
			check_user(UserLogin, GameName, Title)
			msg.WriteString(fmt.Sprintf("%s # is streaming %s %s for %d users.\n", UserLogin, GameName, Title, ViewerCount))
		}
	}
	//Open file and write the current online streamers to file
	//Needs to happen after the check_user() function. Else the file will be truncated by the os.Create and
	//the file will therefore always be empty when the comparsion starts
	f, err := os.Create("/home/jonsson/.local/bin/twitchlist.txt")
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
	userList, err := os.ReadFile("/home/jonsson/.local/bin/twitchlist.txt")
	if err != nil {
		log.Fatal(err)
	}
	if strings.Contains(string(userList), UserLogin) {
		//fmt.Println("User", user, " online since before. User exists in file")
		// This block is not  really needed now
	} else {
		var notifyMsg strings.Builder
		matrix(UserLogin, GameName, Title)
		notifyMsg.WriteString(fmt.Sprintf("%s just went online", UserLogin))
		//notify.Notify("Twitch list", "Twitch user online", notifyMsg.String(), "")
	}
}
