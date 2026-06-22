package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const movementStep = float32(0.1)

type BodyBounds struct {
	Radius       float32
	BottomOffset float32
	TopOffset    float32
}

func MoveWithCollisions(
	pos rl.Vector3,
	delta rl.Vector3,
	solids []Solid,
	body BodyBounds,
) rl.Vector3 {
	distance := max32(abs32(delta.X), abs32(delta.Z))
	steps := max(1, int(math.Ceil(float64(distance/movementStep))))
	stepX := delta.X / float32(steps)
	stepZ := delta.Z / float32(steps)

	for range steps {
		next := pos
		next.X += stepX
		if !bodyTouchesSolid(next, solids, body) {
			pos.X = next.X
		}

		next = pos
		next.Z += stepZ
		if !bodyTouchesSolid(next, solids, body) {
			pos.Z = next.Z
		}
	}

	return pos
}

func bodyTouchesSolid(pos rl.Vector3, solids []Solid, body BodyBounds) bool {
	playerBottom := pos.Y - body.BottomOffset
	playerTop := pos.Y + body.TopOffset

	for _, solid := range solids {
		minY := solid.Pos.Y - solid.Size.Y/2
		maxY := solid.Pos.Y + solid.Size.Y/2
		if playerTop <= minY || playerBottom >= maxY {
			continue
		}

		minX := solid.Pos.X - solid.Size.X/2 - body.Radius
		maxX := solid.Pos.X + solid.Size.X/2 + body.Radius
		minZ := solid.Pos.Z - solid.Size.Z/2 - body.Radius
		maxZ := solid.Pos.Z + solid.Size.Z/2 + body.Radius
		if pos.X > minX && pos.X < maxX && pos.Z > minZ && pos.Z < maxZ {
			return true
		}
	}

	return false
}

func abs32(value float32) float32 {
	if value < 0 {
		return -value
	}
	return value
}

func max32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
