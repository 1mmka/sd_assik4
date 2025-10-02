package main

import "fmt"

type MP3 struct{}

func (mp3 *MP3) PlayMusic() {
	fmt.Println("Plays MP3")
}