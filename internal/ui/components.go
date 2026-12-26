package ui

import (
	"strings"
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

// DefaultTheme retorna a paleta padrão do jogo em Truecolor (24-bit RGB).
func DefaultTheme() Theme {
	goldBright := color.NewRGBColor(255, 224, 102)
	amber := color.NewRGBColor(245, 170, 56)
	cream := color.NewRGBColor(235, 232, 220)
	slate := color.NewRGBColor(102, 118, 148)
	softBlue := color.NewRGBColor(156, 176, 206)
	darkBg := color.NewRGBColor(18, 22, 34)
	emerald := color.NewRGBColor(78, 201, 128)
	deepSlate := color.NewRGBColor(54, 64, 86)
	crimson := color.NewRGBColor(235, 87, 87)
	violet := color.NewRGBColor(186, 122, 255)

	return Theme{
		Base:     tcell.StyleDefault.Foreground(cream).Background(color.Reset),
		Title:    tcell.StyleDefault.Foreground(goldBright).Background(color.Reset).Bold(true),
		Border:   tcell.StyleDefault.Foreground(slate).Background(color.Reset),
		Selected: tcell.StyleDefault.Foreground(darkBg).Background(goldBright).Bold(true),
		Hint:     tcell.StyleDefault.Foreground(softBlue).Background(color.Reset),
		BarFill:  tcell.StyleDefault.Foreground(emerald).Background(color.Reset),
		BarEmpty: tcell.StyleDefault.Foreground(deepSlate).Background(color.Reset),
		Accent:   tcell.StyleDefault.Foreground(amber).Background(color.Reset),
		Danger:   tcell.StyleDefault.Foreground(crimson).Background(color.Reset),
		Mystic:   tcell.StyleDefault.Foreground(violet).Background(color.Reset),
		Farm:     tcell.StyleDefault.Foreground(emerald).Background(color.Reset),
		Muted:    tcell.StyleDefault.Foreground(deepSlate).Background(color.Reset),
	}
}

// PadLines retorna uma cópia das linhas preenchidas com espaços à direita
// para que todas tenham a mesma largura em runas, evitando lixo visual.
func PadLines(lines []string) []string {
	maxWidth := 0
	for _, line := range lines {
		if w := utf8.RuneCountInString(line); w > maxWidth {
			maxWidth = w
		}
	}
	padded := make([]string, len(lines))
	for i, line := range lines {
		w := utf8.RuneCountInString(line)
		if w < maxWidth {
			padded[i] = line + strings.Repeat(" ", maxWidth-w)
		} else {
			padded[i] = line
		}
	}
	return padded
}

// DrawText escreve uma string inteira a partir de (x, y), respeitando grafemas do tcell/v3.
func DrawText(s tcell.Screen, x, y int, style tcell.Style, text string) int {
	if s == nil || y < 0 {
		return 0
	}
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
	if s == nil || w < 2 || h < 2 {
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
	if s == nil || width <= 0 {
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

// DrawMenuItems desenha uma lista vertical centralizada de opções de menu
// com largura uniforme no destaque para evitar saltos visuais.
func DrawMenuItems(s tcell.Screen, startY, width int, labels []string, selected int, normalStyle, selectedStyle tcell.Style) {
	maxLen := 0
	for _, text := range labels {
		if l := utf8.RuneCountInString(text); l > maxLen {
			maxLen = l
		}
	}
	for i, text := range labels {
		pad := maxLen - utf8.RuneCountInString(text)
		leftPad := pad / 2
		rightPad := pad - leftPad
		padded := strings.Repeat(" ", leftPad) + text + strings.Repeat(" ", rightPad)
		label := "   " + padded + "   "
		style := normalStyle
		if i == selected {
			label = " ▸ " + padded + " ◂ "
			style = selectedStyle
		}
		DrawCentered(s, startY+i, width, style, label)
	}
}
