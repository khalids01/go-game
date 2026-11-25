package main

type Enemy struct {
	Name   string
	Health int
	Damage int
	Speed  float64
	X      float64
	Y      float64
}

func EnemyAt(scene *Scene, x, y int) bool {
	for _, enemy := range scene.Enemies {
		if int(enemy.X) == x && int(enemy.Y) == y {
			return true
		}
	}
	return false
}
