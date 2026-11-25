package main

import (
	"fmt"
	"os"
	"time"

	"golang.org/x/term"
)

func main() {
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		fmt.Println("Something went wrong")
		return
	}

	defer term.Restore(fd, oldState)

	const ScreenHeight = 10
	ScreenSize := ScreenSize{
		height: ScreenHeight,
		width:  ScreenHeight * 5,
	}

	player := Player{
		Name:   "Player",
		Health: 100,
		Damage: 20,
		X:      float64(ScreenSize.width / 2),
		Y:      float64(ScreenSize.height / 2),
	}

	enemies := []Enemy{
		{
			Name:   "Slime",
			Health: 30,
			Damage: 5,
			X:      8,
			Y:      3,
		},
		{
			Name:   "Goblin",
			Health: 50,
			Damage: 10,
			X:      3,
			Y:      2,
		},
	}

	scene := Scene{
		Player:  player,
		Enemies: enemies,
	}

	RenderScene(&scene, ScreenSize)

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	inputCh := make(chan string)
	go func() {
		for {
			buffer := make([]byte, 1)
			_, err := os.Stdin.Read(buffer)
			if err != nil {
				inputCh <- "q"
				return
			}
			inputCh <- string(buffer)
		}
	}()

	for {
		select {
		case <-ticker.C:
			RenderScene(&scene, ScreenSize)

		case input := <-inputCh:
			if input == "q" {
				return
			}
			scene.Player.PlayerMove(ParseMovementCommand(input), ScreenSize)
			RenderScene(&scene, ScreenSize)
		}
	}
}
