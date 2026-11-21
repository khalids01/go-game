package main

type MovementCommand int

const (
	MoveStop MovementCommand = iota
	MoveLeft
	MoveRight
	MoveDown
	MoveUp
)

func ParseMovementCommand(input string) MovementCommand {
	switch input {
	case "w":
		return MoveUp
	case "a":
		return MoveLeft
	case "s":
		return MoveDown
	case "d":
		return MoveRight
	}
	return MoveStop
}
