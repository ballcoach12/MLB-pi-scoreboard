//go:build js && wasm

package main

// Minimal Ebitengine app for WASM bundle size measurement
// Tests: Can we render a single pixel and measure the compiled output?

import (
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	screenWidth  = 64
	screenHeight = 32
)

type Game struct {
	pixels []byte
}

func (g *Game) Update() error {
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// Draw a simple red pixel at (10, 10)
	screen.Set(10, 10, color.RGBA{R: 255, G: 0, B: 0, A: 255})
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth*8, screenHeight*8)
	ebiten.SetWindowTitle("Minimal Ebitengine WASM Test")

	game := &Game{}
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
