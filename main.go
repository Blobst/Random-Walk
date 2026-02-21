package main

import (
	"fmt"
	"math/rand/v2"
	"os"

	"github.com/veandco/go-sdl2/sdl"
)

const (
	width      = 1000
	height     = 900
	scale      = 10
	agent_size = 2
)

type Velocity struct {
	vx, vy int
}

type Agent struct {
	x, y   int
	colour RGB
}

type RGB struct {
	r, g, b float32
}

func create_agents(pagents []*Agent, num_agents int) {
	for i := range num_agents {
		var h float32 = float32(rand.IntN(360))
		var rgb RGB = hsl2rgb(h, 1, 0.5)
		pagents[i] = &Agent{
			x:      width / 2,
			y:      height / 2,
			colour: rgb,
		}
	}
}

func move_agent(surface *sdl.Surface, agent *Agent) {
	rect := sdl.Rect{
		X: int32(agent.x),
		Y: int32(agent.y),
		W: agent_size,
		H: agent_size,
	}

	v := get_rand_v()
	rgb := agent.colour

	for range scale {
		agent.x += v.vx
		agent.y += v.vy

		rect.X = int32(agent.x)
		rect.Y = int32(agent.y)

		colour := sdl.MapRGB(
			surface.Format,
			uint8(rgb.r),
			uint8(rgb.g),
			uint8(rgb.b),
		)

		surface.FillRect(&rect, colour)
	}
}
func get_rand_v() Velocity {
	choice := rand.IntN(4)
	fmt.Printf("%d\n", choice)
	switch choice {
	case 0: // up
		return Velocity{0, -1}
	case 1: // down
		return Velocity{0, 1}
	case 2: // left
		return Velocity{-1, 0}
	case 3: // right
		return Velocity{1, 0}
	default:
		fmt.Fprintf(os.Stderr, "Impossible Random Value %d encounterd\n", choice)
		os.Exit(1)
	}
	return Velocity{}
}

func hue2rgb(p float32, q float32, t float32) float32 {
	if t < 0 {
		t += 1
	}
	if t > 1 {
		t -= 1
	}
	if t < 1./6 {
		return p + (q-p)*6*t
	}
	if t < 1./2 {
		return q
	}
	if t < 2./3 {
		return p + (q-p)*(2./3-t)*6
	}

	return p
}

func hsl2rgb(h float32, s float32, l float32) RGB {
	var result RGB
	var q float32
	l255 := l * 255

	if 0 == s {
		result.r = l255
		result.g = l255
		result.b = l255
	} else {
		if l < 0.5 {
			q = l * (1 + s)
		} else {
			q = l + s - l*s
		}
		var p float32 = 2*l - q
		result.r = hue2rgb(p, q, h/360+1./3) * 255
		result.g = hue2rgb(p, q, h/360) * 255
		result.b = hue2rgb(p, q, h/360-1./3) * 255
	}
	return result
}

func main() {

	var num_agents int = 200
	var h float32 = float32(rand.IntN(360))
	var rgb RGB = hsl2rgb(h, 1, 0.5)
	sdl.Init(sdl.INIT_EVERYTHING)
	window, err := sdl.CreateWindow("Random walk", sdl.WINDOWPOS_CENTERED, sdl.WINDOWPOS_CENTERED, width, height, 0)

	if err != nil {
		panic(err)
	}

	surface, err := window.GetSurface()

	if err != nil {
		panic(err)
	}

	//	rect := sdl.Rect{
	//		X: width / 2,
	//		Y: height / 2,
	//		W: 2,
	//		H: 2,
	//	}

	pagents := make([]*Agent, num_agents)

	for i := range pagents {
		pagents[i] = &Agent{
			x:      width / 2,
			y:      height / 2,
			colour: rgb,
		}
	}

	create_agents(pagents, num_agents)

	app_running := true

	for app_running {
		// var event sdl.Event
		for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
			switch event.(type) {
			case *sdl.QuitEvent:
				app_running = false
			}
		}

		for i := range num_agents {
			move_agent(surface, pagents[i])
		}
		window.UpdateSurface()
		sdl.Delay(20)
	}
}
