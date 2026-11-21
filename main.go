package main

import (
	"fmt"
	"os"

	"golang.org/x/term"
)

func main() {
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		fmt.Println("Something went wrong")
	}

	defer term.Restore(fd, oldState)

	player := Player{
		Name:   "Player",
		Health: 100,
		Damage: 20,
		X:      0,
		Y:      0,
	}

	enemies := []Enemy{
		{
			Name:   "Slime",
			Health: 30,
			Damage: 5,
			X:      5,
			Y:      0,
		},
		{
			Name:   "Goblin",
			Health: 50,
			Damage: 10,
			X:      8,
			Y:      2,
		},
	}

	scene := Scene{
		Player:  player,
		Enemies: enemies,
	}

	fmt.Printf("%+v", scene)

	for {
		fmt.Print("\n Direction (w/a/s/d/q): ")
		buffer := make([]byte, 1)
		_, err := os.Stdin.Read(buffer)
		input := string(buffer)

		if err != nil {
			fmt.Println("Could not read input: ", err)
			return
		}

		if input == "q" {
			break
		}

		scene.Player.PlayerMove(ParseMovementCommand(input))
		fmt.Printf("Position: (%g, %g) \r\n", scene.Player.X, scene.Player.Y)
	}
}
