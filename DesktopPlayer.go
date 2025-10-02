package main

import "fmt"

type DesktopPlayer struct {
	player IMusicPlayer
}

func (dp *DesktopPlayer) Play() {
	fmt.Println("Play request for DesktopPlayer")
	dp.player.PlayMusic()
}

func (dp *DesktopPlayer) SetMusicPlayer(player IMusicPlayer) {
	dp.player = player
}