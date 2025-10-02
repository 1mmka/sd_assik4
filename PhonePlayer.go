package main

import "fmt"

type PhonePlayer struct {
	player IMusicPlayer
}

func (pp *PhonePlayer) Play() {
	fmt.Println("Play request for PhonePlayer")
	pp.player.PlayMusic()
}

func (pp *PhonePlayer) SetMusicPlayer(player IMusicPlayer) {
	pp.player = player
}