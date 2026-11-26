package main

import (
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	WIDTH   = 800
	HEIGHT  = 600
	VWIDTH  = 4
	VHEIGHT = 3
	D       = 4
)

type vec3f struct {
	x float64
	y float64
	z float64
}

type vec2i struct {
	x int
	y int
}

type vec2f struct {
	x float64
	y float64
}

var canvas [HEIGHT][WIDTH]int

func project(v vec3f) vec2f {
	dx := v.x * D / v.z
	dy := v.y * D / v.z
	return vec2f{dx, dy}
}

func convert(v vec2f) vec2i {
	dx := ((v.x * WIDTH) / VWIDTH) + WIDTH/2
	dy := HEIGHT/2 - ((v.y * HEIGHT) / VHEIGHT)
	return vec2i{int(dx), int(dy)}
}

// f(i) = d
// P(i0, d0)
// P(i1, d1)
// dd/di
func lerp(i0 int, d0 int, i1 int, d1 int) []int {
	if i0 == i1 {
		return []int{d0}
	}
	buffer := []int{}
	dd, di := d1-d0, i1-i0
	m := float64(dd) / float64(di)
	for i := 0; i < di; i++ {
		buffer = append(buffer, int(math.Round(float64(d0)+float64(i)*m)))
	}
	return buffer
}

func line(p0 vec2i, p1 vec2i, color int) {
	dx, dy := p1.x-p0.x, p1.y-p0.y
	if math.Abs(float64(dx)) > math.Abs(float64(dy)) {
		if p0.x <= p1.x {
			buffer := lerp(p0.x, p0.y, p1.x, p1.y)
			for n, point := range buffer {
				canvas[point][p0.x+n] = color
			}
			return
		}
		line(p1, p0, color)
		return
	}
	if p0.y <= p1.y {
		buffer := lerp(p0.y, p0.x, p1.y, p1.x)
		for n, point := range buffer {
			canvas[p0.y+n][point] = color
		}
		return
	}
	line(p1, p0, color)
}

func wireframe(p0 vec2i, p1 vec2i, p2 vec2i, color int) {
	line(p0, p1, color)
	line(p1, p2, color)
	line(p2, p0, color)
}

func main() {
	rl.InitWindow(800, 600, "Hello")
	defer rl.CloseWindow()
	for !rl.WindowShouldClose() {
		for y := 0; y < HEIGHT; y++ {
			for x := 0; x < WIDTH; x++ {
				canvas[y][x] = 0
			}
		}
		t := rl.GetTime()
		dx := func(origin float64) float64 {
			return origin + 1*(math.Cos(t))
		}
		// The four "front" vertices
		vAf := vec3f{dx(-0.5), -0.5, 5}
		vBf := vec3f{dx(-0.5), 0.5, 5}
		vCf := vec3f{dx(0.5), 0.5, 5}
		vDf := vec3f{dx(0.5), -0.5, 5}
		vAb := vec3f{dx(-0.5), -0.5, 6}
		vBb := vec3f{dx(-0.5), 0.5, 6}
		vCb := vec3f{dx(0.5), 0.5, 6}
		vDb := vec3f{dx(0.5), -0.5, 6}

		rl.GetTime()

		// The front face
		line(convert(project(vAf)), convert(project(vBf)), 0xFF0000)
		line(convert(project(vBf)), convert(project(vCf)), 0xFF0000)
		line(convert(project(vCf)), convert(project(vDf)), 0xFF0000)
		line(convert(project(vDf)), convert(project(vAf)), 0xFF0000)
		line(convert(project(vAb)), convert(project(vBb)), 0x0000FF)
		line(convert(project(vBb)), convert(project(vCb)), 0x0000FF)
		line(convert(project(vCb)), convert(project(vDb)), 0x0000FF)
		line(convert(project(vDb)), convert(project(vAb)), 0x0000FF)
		line(convert(project(vAf)), convert(project(vAb)), 0x00FF00)
		line(convert(project(vBf)), convert(project(vBb)), 0x00FF00)
		line(convert(project(vCf)), convert(project(vCb)), 0x00FF00)
		line(convert(project(vDf)), convert(project(vDb)), 0x00FF00)

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		for y := 0; y < HEIGHT; y++ {
			for x := 0; x < WIDTH; x++ {
				col := canvas[y][x]
				rl.DrawPixel(int32(x), int32(y), color.RGBA{
					R: uint8((col) >> 16 & 0xFF),
					B: uint8((col) >> 0 & 0xFF),
					G: uint8((col) >> 8 & 0xFF),
					A: 0xFF,
				})
			}
		}
		rl.EndDrawing()
	}
}
