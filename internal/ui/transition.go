package ui

import (
	"math"
	"strings"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

// TransitionEffect define uma animação de transição customizável entre telas.
// progress varia de 0.0 (aberta) até 1.0 (totalmente coberta).
type TransitionEffect interface {
	Draw(s tcell.Screen, width, height int, progress float64)
}

func clampProgress(p float64) float64 {
	if p < 0 {
		return 0
	}
	if p > 1 {
		return 1
	}
	return p
}

func safeBlockRune(r, fallback string) string {
	if r == "" {
		return fallback
	}
	runes := []rune(r)
	if len(runes) == 0 {
		return fallback
	}
	return string(runes[0])
}

func easeInOutCubic(p float64) float64 {
	p = clampProgress(p)
	if p < 0.5 {
		return 4 * p * p * p
	}
	return 1 - math.Pow(-2*p+2, 3)/2
}

func shadedStyles(base tcell.Style) (solid, edge1, edge2, edge3 tcell.Style) {
	solid = base.Foreground(color.NewRGBColor(14, 18, 28)).Background(color.NewRGBColor(14, 18, 28))
	edge1 = base.Foreground(color.NewRGBColor(62, 52, 88)).Background(color.NewRGBColor(14, 18, 28))
	edge2 = base.Foreground(color.NewRGBColor(146, 118, 84)).Background(color.NewRGBColor(24, 22, 36))
	edge3 = base.Foreground(color.NewRGBColor(235, 196, 108))
	return
}

// CurtainTransition fecha e abre duas cortinas a partir do topo e da base (padrão).
type CurtainTransition struct {
	Rune  string
	Style tcell.Style
}

// Draw renderiza o fechamento vertical das cortinas com borda suave de sombreamento em blocos ░▒▓█.
func (c CurtainTransition) Draw(s tcell.Screen, width, height int, progress float64) {
	if s == nil || width <= 0 || height <= 0 {
		return
	}
	p := clampProgress(progress)
	if p <= 0 {
		return
	}
	ch := safeBlockRune(c.Rune, "█")
	solidLine := strings.Repeat(ch, width)
	half := (height + 1) / 2
	cover := int(math.Round(float64(half) * p))
	if p >= 1 || cover > half {
		cover = half
	}
	if cover <= 0 {
		return
	}

	solidSt, edge1St, edge2St, edge3St := shadedStyles(c.Style)
	edgeLineW := strings.Repeat("▓", width)
	edgeLineM := strings.Repeat("▒", width)
	edgeLineL := strings.Repeat("░", width)

	for y := 0; y < cover; y++ {
		distFromEdge := cover - 1 - y
		if p < 1 {
			switch distFromEdge {
			case 0:
				s.PutStrStyled(0, y, edgeLineL, edge3St)
				continue
			case 1:
				s.PutStrStyled(0, y, edgeLineM, edge2St)
				continue
			case 2:
				s.PutStrStyled(0, y, edgeLineW, edge1St)
				continue
			}
		}
		s.PutStrStyled(0, y, solidLine, solidSt)
	}
	for y := height - cover; y < height; y++ {
		if y < 0 {
			continue
		}
		distFromEdge := y - (height - cover)
		if p < 1 {
			switch distFromEdge {
			case 0:
				s.PutStrStyled(0, y, edgeLineL, edge3St)
				continue
			case 1:
				s.PutStrStyled(0, y, edgeLineM, edge2St)
				continue
			case 2:
				s.PutStrStyled(0, y, edgeLineW, edge1St)
				continue
			}
		}
		s.PutStrStyled(0, y, solidLine, solidSt)
	}
}

// WipeTransition varre a tela da esquerda para a direita.
type WipeTransition struct {
	Rune  string
	Style tcell.Style
}

// Draw renderiza a varredura horizontal com borda de transição em blocos ▓▒░ e cores RGB.
func (w WipeTransition) Draw(s tcell.Screen, width, height int, progress float64) {
	if s == nil || width <= 0 || height <= 0 {
		return
	}
	p := clampProgress(progress)
	if p <= 0 {
		return
	}
	ch := safeBlockRune(w.Rune, "█")
	cols := int(math.Round(float64(width) * p))
	if p >= 1 || cols > width {
		cols = width
	}
	if cols <= 0 {
		return
	}

	solidSt, edge1St, edge2St, edge3St := shadedStyles(w.Style)
	edgeLen := 0
	if p < 1 {
		edgeLen = 3
		if cols < edgeLen {
			edgeLen = cols
		}
	}
	solidCols := cols - edgeLen
	solidLine := ""
	if solidCols > 0 {
		solidLine = strings.Repeat(ch, solidCols)
	}

	for y := 0; y < height; y++ {
		if solidCols > 0 {
			s.PutStrStyled(0, y, solidLine, solidSt)
		}
		if p < 1 {
			if edgeLen >= 3 {
				s.Put(solidCols, y, "▓", edge1St)
				s.Put(solidCols+1, y, "▒", edge2St)
				s.Put(solidCols+2, y, "░", edge3St)
			} else if edgeLen == 2 {
				s.Put(solidCols, y, "▒", edge2St)
				s.Put(solidCols+1, y, "░", edge3St)
			} else if edgeLen == 1 {
				s.Put(solidCols, y, "░", edge3St)
			}
		}
	}
}

// Transition controla o ciclo de vida de uma transição (fechar -> onMid -> abrir).
type Transition struct {
	Effect   TransitionEffect
	Duration time.Duration
	elapsed  time.Duration
	midFired bool
	onMid    func()
	active   bool
}

// NewTransition cria uma nova transição reutilizável com qualquer TransitionEffect.
func NewTransition(effect TransitionEffect, duration time.Duration, onMid func()) *Transition {
	if duration <= 0 {
		duration = 260 * time.Millisecond
	}
	if effect == nil {
		theme := DefaultTheme()
		effect = CurtainTransition{Rune: "█", Style: theme.Border}
	}
	return &Transition{
		Effect:   effect,
		Duration: duration,
		onMid:    onMid,
		active:   true,
	}
}

// DefaultTransition cria a transição padrão do jogo.
func DefaultTransition(onMid func()) *Transition {
	theme := DefaultTheme()
	return NewTransition(CurtainTransition{Rune: "█", Style: theme.Border}, 260*time.Millisecond, onMid)
}

// Active indica se a transição ainda está em execução.
func (t *Transition) Active() bool {
	return t != nil && t.active
}

// Update avança a animação; dispara onMid na metade e retorna false ao concluir.
func (t *Transition) Update(dt time.Duration) bool {
	if !t.Active() {
		return false
	}
	if dt <= 0 {
		return true
	}
	t.elapsed += dt
	half := t.Duration / 2
	if !t.midFired && t.elapsed >= half {
		t.midFired = true
		if t.onMid != nil {
			t.onMid()
		}
	}
	if t.elapsed >= t.Duration {
		t.active = false
		return false
	}
	return true
}

// Draw desenha a sobreposição da transição para o quadro atual.
func (t *Transition) Draw(s tcell.Screen, width, height int) {
	if !t.Active() || t.Effect == nil || s == nil || width <= 0 || height <= 0 {
		return
	}
	half := float64(t.Duration) / 2.0
	if half <= 0 {
		return
	}
	var progress float64
	if float64(t.elapsed) <= half {
		progress = easeInOutCubic(float64(t.elapsed) / half)
	} else {
		progress = easeInOutCubic(1.0 - (float64(t.elapsed)-half)/half)
	}
	t.Effect.Draw(s, width, height, clampProgress(progress))
}
