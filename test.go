package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	WIDTH  = 800
	HEIGHT = 600
)

type canvas [][]int

func convert(x int, y int) (int, int) {
	dx := x + WIDTH/2
	dy := y - HEIGHT/2
	return dx, dy
}

func main() {
	rl.InitWindow(800, 600, "Hello")
	defer rl.CloseWindow()
	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		rl.DrawPixel(0, 0, rl.White)

		rl.EndDrawing()
	}
}
