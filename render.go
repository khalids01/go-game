package main

import "fmt"

func RenderScene(scene *Scene) {
	const height = 25
	const width = height * 5
	fmt.Print("\x1b[H")
	for y := range height {
		for x := range width {
			if int(scene.Player.Y) == y && int(scene.Player.X) == x {
				fmt.Print(`A`)
			} else if y == 0 || y == height-1 || x == 0 || x == width-1 {
				fmt.Print(".")
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Print("\r\n")
	}
}
