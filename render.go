package main

import (
	"fmt"
)

type ScreenSize struct {
	height int
	width  int
}

func RenderScene(scene *Scene, screenSize ScreenSize) {
	fmt.Print("\x1b[H")
	for y := range screenSize.height {
		for x := range screenSize.width {
			if int(scene.Player.Y) == y && int(scene.Player.X) == x {
				fmt.Print(`A`)
			} else if EnemyAt(scene, x, y) {
				fmt.Print("E")
			} else if y == 0 || y == screenSize.height-1 || x == 0 || x == screenSize.width-1 {
				fmt.Print(".")
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Print("\r\n")
	}
}
