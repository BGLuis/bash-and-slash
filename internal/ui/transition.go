package ui

import (
	"time"

	"github.com/gdamore/tcell/v3"
)

// TransitionEffect define uma animação de transição customizável entre telas.
// progress varia de 0.0 (aberta) até 1.0 (totalmente coberta).
type TransitionEffect interface {
	Draw(s tcell.Screen, width, height int, progress float64)
}

// CurtainTransition fecha e abre duas cortinas a partir do topo e da base (padrão).
type CurtainTransition struct {
	Rune  string
	Style tcell.Style
}

// Draw renderiza o fechamento vertical das cortinas.
func (c CurtainTransition) Draw(s tcell.Screen, width, height int, progress float64) {
	ch := c.Rune
	if ch == "" {
		ch = "█"
	}
	cover := int(float64(height) * 0.5 * progress)
	if cover > height {
		cover = height
	}
	for y := 0; y < cover; y++ {
		for x := 0; x < width; x++ {
			s.Put(x, y, ch, c.Style)
		}
	}
	for y := height - cover; y < height; y++ {
		if y >= 0 {
			for x := 0; x < width; x++ {
				s.Put(x, y, ch, c.Style)
			}
		}
	}
}

// WipeTransition varre a tela da esquerda para a direita.
type WipeTransition struct {
	Rune  string
	Style tcell.Style
}

// Draw renderiza a varredura horizontal.
func (w WipeTransition) Draw(s tcell.Screen, width, height int, progress float64) {
	ch := w.Rune
	if ch == "" {
		ch = "▓"
	}
	cols := int(float64(width) * progress)
	if cols > width {
		cols = width
	}
	for y := 0; y < height; y++ {
		for x := 0; x < cols; x++ {
			s.Put(x, y, ch, w.Style)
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
	if !t.Active() || t.Effect == nil || width <= 0 || height <= 0 {
		return
	}
	half := float64(t.Duration) / 2.0
	if half <= 0 {
		return
	}
	var progress float64
	if float64(t.elapsed) <= half {
		progress = float64(t.elapsed) / half
	} else {
		progress = 1.0 - (float64(t.elapsed)-half)/half
	}
	if progress < 0 {
		progress = 0
	} else if progress > 1 {
		progress = 1
	}
	t.Effect.Draw(s, width, height, progress)
}
