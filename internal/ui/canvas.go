package ui

import (
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

// Canvas representa uma grade de subpixels renderizada com half-blocks (▀),
// dobrando a resolução vertical no terminal.
type Canvas struct {
	Width  int
	Height int
	pixels []color.Color
}

// NewCanvas cria um canvas com dimensões (width, height) em subpixels.
func NewCanvas(width, height int) *Canvas {
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	c := &Canvas{
		Width:  width,
		Height: height,
		pixels: make([]color.Color, width*height),
	}
	c.Clear()
	return c
}

// Clear limpa todos os subpixels para color.Reset.
func (c *Canvas) Clear() {
	for i := range c.pixels {
		c.pixels[i] = color.Reset
	}
}

// Set define a cor de um subpixel (x, y) se estiver dentro dos limites.
func (c *Canvas) Set(x, y int, col color.Color) {
	if x < 0 || x >= c.Width || y < 0 || y >= c.Height {
		return
	}
	c.pixels[y*c.Width+x] = col
}

// Get retorna a cor do subpixel (x, y), ou color.Reset se estiver fora dos limites.
func (c *Canvas) Get(x, y int) color.Color {
	if x < 0 || x >= c.Width || y < 0 || y >= c.Height {
		return color.Reset
	}
	return c.pixels[y*c.Width+x]
}

// Render desenha o canvas na tela a partir de (originX, originY) usando '▀'.
// Foreground representa o subpixel superior e Background o subpixel inferior.
func (c *Canvas) Render(s tcell.Screen, originX, originY int) {
	if s == nil || c.Width == 0 || c.Height == 0 {
		return
	}
	for y := 0; y < c.Height; y += 2 {
		row := originY + y/2
		if row < 0 {
			continue
		}
		for x := 0; x < c.Width; x++ {
			col := originX + x
			if col < 0 {
				continue
			}
			top := c.pixels[y*c.Width+x]
			bottom := color.Reset
			if y+1 < c.Height {
				bottom = c.pixels[(y+1)*c.Width+x]
			}
			if top == color.Reset && bottom == color.Reset {
				continue
			}
			style := tcell.StyleDefault.Foreground(top).Background(bottom)
			s.Put(col, row, "▀", style)
		}
	}
}
