package main

type Player struct {
	Name   string
	Health int
	Damage int
	Speed  float64
	X      float64
	Y      float64
}

func (p *Player) PlayerTakeDamage(amount int) {
	if p.Health < amount {
		p.Health = 0
		return
	}
	p.Health = p.Health - amount
}

func (p *Player) IsPlayerAlive() bool {
	return p.Health > 0
}

func (p *Player) PlayerMove(command MovementCommand) {
	switch command {
	case MoveLeft:
		p.X -= 1
	case MoveRight:
		p.X += 1
	case MoveDown:
		p.Y += 1
	case MoveUp:
		p.Y -= 1
	}
}
