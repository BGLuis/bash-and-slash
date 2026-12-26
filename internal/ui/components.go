package ui

import (
	"unicode/utf8"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

// Theme centraliza os estilos visuais compartilhados pelas telas.
type Theme struct {
	Base     tcell.Style
	Title    tcell.Style
	Border   tcell.Style
	Selected tcell.Style
	Hint     tcell.Style
	BarFill  tcell.Style
	BarEmpty tcell.Style
	Accent   tcell.Style
	Danger   tcell.Style
	Mystic   tcell.Style
	Farm     tcell.Style
	Muted    tcell.Style
}

// DefaultTheme retorna a paleta padrão do jogo.
func DefaultTheme() Theme {
	return Theme{
		Base:     tcell.StyleDefault.Foreground(color.White).Background(color.Reset),
		Title:    tcell.StyleDefault.Foreground(color.Gold).Background(color.Reset).Bold(true),
		Border:   tcell.StyleDefault.Foreground(color.Gray).Background(color.Reset),
		Selected: tcell.StyleDefault.Foreground(color.Black).Background(color.Gold).Bold(true),
		Hint:     tcell.StyleDefault.Foreground(color.Silver).Background(color.Reset),
		BarFill:  tcell.StyleDefault.Foreground(color.Green).Background(color.Reset),
		BarEmpty: tcell.StyleDefault.Foreground(color.DarkGray).Background(color.Reset),
		Accent:   tcell.StyleDefault.Foreground(color.Yellow).Background(color.Reset),
		Danger:   tcell.StyleDefault.Foreground(color.Red).Background(color.Reset),
		Mystic:   tcell.StyleDefault.Foreground(color.Purple).Background(color.Reset),
		Farm:     tcell.StyleDefault.Foreground(color.Green).Background(color.Reset),
		Muted:    tcell.StyleDefault.Foreground(color.DarkGray).Background(color.Reset),
	}
}

// DrawText escreve uma string inteira a partir de (x, y), respeitando grafemas do tcell/v3.
func DrawText(s tcell.Screen, x, y int, style tcell.Style, text string) int {
	col := x
	for text != "" {
		var w int
		text, w = s.Put(col, y, text, style)
		if w == 0 {
			break
		}
		col += w
	}
	return col - x
}

// DrawCentered desenha um texto centralizado horizontalmente na linha y.
func DrawCentered(s tcell.Screen, y, width int, style tcell.Style, text string) {
	if y < 0 || width <= 0 {
		return
	}
	textWidth := utf8.RuneCountInString(text)
	x := (width - textWidth) / 2
	if x < 0 {
		x = 0
	}
	DrawText(s, x, y, style, text)
}

// DrawBox desenha uma moldura simples ocupando o retângulo (x, y, w, h).
func DrawBox(s tcell.Screen, x, y, w, h int, style tcell.Style) {
	if w < 2 || h < 2 {
		return
	}
	x2 := x + w - 1
	y2 := y + h - 1
	s.Put(x, y, "┌", style)
	s.Put(x2, y, "┐", style)
	s.Put(x, y2, "└", style)
	s.Put(x2, y2, "┘", style)
	for col := x + 1; col < x2; col++ {
		s.Put(col, y, "─", style)
		s.Put(col, y2, "─", style)
	}
	for row := y + 1; row < y2; row++ {
		s.Put(x, row, "│", style)
		s.Put(x2, row, "│", style)
	}
}

// DrawBar desenha uma barra de progresso (HP, XP, colheita idle) em blocos.
func DrawBar(s tcell.Screen, x, y, width int, ratio float64, fillStyle, emptyStyle tcell.Style) {
	if width <= 0 {
		return
	}
	if ratio < 0 {
		ratio = 0
	} else if ratio > 1 {
		ratio = 1
	}
	filled := int(ratio * float64(width))
	for i := 0; i < width; i++ {
		if i < filled {
			s.Put(x+i, y, "█", fillStyle)
		} else {
			s.Put(x+i, y, "░", emptyStyle)
		}
	}
}

// DrawMenuItems desenha uma lista vertical centralizada de opções de menu.
func DrawMenuItems(s tcell.Screen, startY, width int, labels []string, selected int, normalStyle, selectedStyle tcell.Style) {
	for i, text := range labels {
		label := "  " + text + "  "
		style := normalStyle
		if i == selected {
			label = "> " + text + " <"
			style = selectedStyle
		}
		DrawCentered(s, startY+i, width, style, label)
	}
}
