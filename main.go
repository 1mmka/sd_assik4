package main

import "fmt"

func main () {
	mp3 := &MP3{}
	wav := &WAV{}

	phonePlayer := &PhonePlayer{}
	phonePlayer.SetMusicPlayer(mp3)
	phonePlayer.Play()

	fmt.Println()

	phonePlayer.SetMusicPlayer(wav)
	phonePlayer.Play()

	fmt.Println()

	// -------

	desktopPlayer := &DesktopPlayer{}
	desktopPlayer.SetMusicPlayer(mp3)
	desktopPlayer.Play()

	fmt.Println()

	desktopPlayer.SetMusicPlayer(wav)
	desktopPlayer.Play()

	fmt.Println()
}