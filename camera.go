package main

import rl "github.com/gen2brain/raylib-go/raylib"

func NewCamera() rl.Camera3D {
	return rl.Camera3D{
		Position: rl.NewVector3(10, 10, 10),
		Target:   rl.NewVector3(0, 0, 0),
		Up:       rl.NewVector3(0, 1, 0),
		Fovy:     45,
	}
}

func CameraUpdate(camera *rl.Camera3D, player Player) {
	// camera follows player
	camera.Target = player.Pos
	camera.Position = rl.NewVector3(
		player.Pos.X,
		player.Pos.Y+8,
		player.Pos.Z+10,
	)
}
