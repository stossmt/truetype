package main

import (
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	W = 640
	H = 480
)

var (
	RED = RGBA{255, 0, 0, 255}
)

type RGBA struct{ R, G, B, A uint8 }

type Buffer struct {
	w  int
	fb []byte
}

func (b Buffer) Raw() []byte {
	return b.fb
}

func (b Buffer) Set(x, y int, c RGBA) {
	i := ((y)*b.w + x) * 4
	b.fb[i+0] = c.R
	b.fb[i+1] = c.G
	b.fb[i+2] = c.B
	b.fb[i+3] = c.A
}

func NewBuffer(w, h int) Buffer {
	fb := make([]byte, w*h*4)
	// initialize to white
	for i := range fb {
		fb[i] = 255
	}
	return Buffer{
		w:  w,
		fb: fb,
	}
}

type Game struct {
	buffer Buffer
	frame  *ebiten.Image
}

func NewGame(buffer Buffer) *Game {
	g := &Game{
		buffer: buffer,
		frame:  ebiten.NewImage(W, H),
	}
	return g
}

func (g *Game) Update() error {
	// Upload the framebuffer
	g.frame.WritePixels(g.buffer.Raw())
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// Draw the framebuffer
	screen.DrawImage(g.frame, nil)
}

func (g *Game) Layout(outsideW, outsideH int) (int, int) {
	return W, H
}

func renderFont(buffer Buffer) error {
	time.Sleep(time.Second * 5)

	startX := W/2 - 10
	stopX := W/2 + 10
	startY := H/2 - 10
	stopY := H/2 + 10

	for y := startY; y < stopY; y++ {
		for x := startX; x < stopX; x++ {
			buffer.Set(x, y, RED)
		}
	}

	return nil
}

func main() {
	ebiten.SetWindowSize(W, H)
	ebiten.SetWindowTitle("TrueType")

	buffer := NewBuffer(W, H)

	go func() {
		err := renderFont(buffer)
		if err != nil {
			log.Fatal(err)
		}
	}()

	if err := ebiten.RunGame(NewGame(buffer)); err != nil {
		log.Fatal(err)
	}
}
