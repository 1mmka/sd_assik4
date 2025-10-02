package main

import "fmt"

type WAV struct{}

func (mp3 *WAV) PlayMusic() {
	fmt.Println("Plays WAV")
}