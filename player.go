package main

import rl "github.com/gen2brain/raylib-go/raylib"

type Player struct {
	Pos      rl.Vector3
	Velocity rl.Vector3
	Speed    float32
	OnGround bool
}

const (
	playerRadius       = float32(0.35)
	playerBottomOffset = float32(0.65)
	playerTopOffset    = float32(1.25)
	respawnHeight      = float32(-10)
)

var playerBounds = BodyBounds{
	Radius:       playerRadius,
	BottomOffset: playerBottomOffset,
	TopOffset:    playerTopOffset,
}

func NewPlayer(station Station) Player {
	player := Player{
		Speed: 5,
	}
	player.Respawn(station)
	return player
}

func (p *Player) Respawn(station Station) {
	p.Pos = station.PlayerSpawnPoint()
	p.Velocity = rl.NewVector3(0, 0, 0)
	p.OnGround = true
}

func (p *Player) Update(dt float32, station Station) {
	move := rl.NewVector3(0, 0, 0)

	if rl.IsKeyDown(rl.KeyW) {
		move.Z -= 1
	}
	if rl.IsKeyDown(rl.KeyS) {
		move.Z += 1
	}
	if rl.IsKeyDown(rl.KeyA) {
		move.X -= 1
	}
	if rl.IsKeyDown(rl.KeyD) {
		move.X += 1
	}

	speed := p.Speed
	if rl.IsKeyDown(rl.KeyLeftShift) {
		speed *= 2
	}

	// normalize diagonal movement
	if move.X != 0 || move.Z != 0 {
		move = rl.Vector3Normalize(move)
		p.Pos = MoveWithCollisions(
			p.Pos,
			rl.NewVector3(move.X*speed*dt, 0, move.Z*speed*dt),
			station.Solids,
			playerBounds,
		)
	}

	// jump
	if rl.IsKeyPressed(rl.KeySpace) && p.OnGround {
		p.Velocity.Y = 8
		p.OnGround = false
	}

	previousBottom := p.Pos.Y - playerBottomOffset
	p.Velocity.Y -= 20 * dt
	p.Pos.Y += p.Velocity.Y * dt

	// Floors only exist where the station has a platform. Open edges let the
	// player leave the station and fall.
	floorY, hasFloor := station.FloorHeightAt(p.Pos.X, p.Pos.Z)
	currentBottom := p.Pos.Y - playerBottomOffset
	if hasFloor && p.Velocity.Y <= 0 &&
		previousBottom >= floorY-0.02 && currentBottom <= floorY {
		p.Pos.Y = floorY + playerBottomOffset
		p.Velocity.Y = 0
		p.OnGround = true
	} else {
		p.OnGround = false
	}

	if p.Pos.Y < respawnHeight {
		p.Respawn(station)
	}
}

func (p *Player) Draw() {
	rl.DrawCapsule(
		rl.NewVector3(p.Pos.X, p.Pos.Y-0.3, p.Pos.Z),
		rl.NewVector3(p.Pos.X, p.Pos.Y+0.9, p.Pos.Z),
		playerRadius,
		8,
		8,
		rl.SkyBlue,
	)
}
