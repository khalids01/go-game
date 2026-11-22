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

func (p *Player) PlayerMove(command MovementCommand, screenSize ScreenSize) {
	switch command {
	case MoveLeft:
		if p.X > 1 {
			p.X -= 1
		}
	case MoveRight:
		if p.X < float64(screenSize.width-2) {
			p.X += 1
		}
	case MoveDown:
		if p.Y < float64(screenSize.height-1) {
			p.Y += 1
		}
	case MoveUp:
		if p.Y > 1 {
			p.Y -= 1
		}
	}
}
