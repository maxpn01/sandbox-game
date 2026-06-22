package main

import rl "github.com/gen2brain/raylib-go/raylib"

func main() {
	rl.InitWindow(1280, 720, "spaceship ai sandbox")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	station := NewStation()
	player := NewPlayer(station)
	camera := NewCamera()

	for !rl.WindowShouldClose() {
		dt := rl.GetFrameTime()

		player.Update(dt, station)
		CameraUpdate(&camera, player)

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		rl.BeginMode3D(camera)

		station.Draw()
		player.Draw()

		rl.EndMode3D()

		rl.DrawText("Spaceship AI Sandbox", 20, 20, 24, rl.RayWhite)

		rl.EndDrawing()
	}
}
