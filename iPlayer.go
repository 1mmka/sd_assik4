package main

type IPlayer interface {
	Play()
	SetMusicPlayer(IMusicPlayer)
}