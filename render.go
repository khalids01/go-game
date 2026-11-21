package main

import "fmt"

func RenderScene(scene *Scene) {
	const height = 25
	const width = height * 5
	fmt.Print("\x1b[H")
	for i := range height {
		for j := range width {
			if int(scene.Player.Y) == i && int(scene.Player.X) == j {
				fmt.Print(`A`)
			} else {
				fmt.Print(".")
			}
		}
		fmt.Print("\r\n")
	}
}
