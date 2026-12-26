package ui

import (
	"fmt"

	"github.com/BGLuis/bash-and-slash/internal/config"
	"github.com/gdamore/tcell/v3"
)

// NewGameAction representa a ação disparada no modal de novo jogo.
type NewGameAction int

const (
	NewGameNone NewGameAction = iota
	NewGameConfirm
	NewGameCancel
)

// Profession representa uma profissão pré-morte (classe inicial).
type Profession struct {
	ID          string
	Name        string
	Description string
}

// DefaultProfessions retorna as profissões definidas no GDD.
func DefaultProfessions() []Profession {
	return []Profession{
		{ID: "clt", Name: "CLT / Estagiário", Description: "Alta resistência e mais vida inicial."},
		{ID: "motoboy", Name: "Motoboy / Entregador", Description: "Alta agilidade, esquiva e crítico."},
		{ID: "programmer", Name: "Programador / Nerd", Description: "Foco em mente/sorte e minigames."},
		{ID: "bbq", Name: "Churrasqueiro / Cozinheiro", Description: "Força alta e mais cura com comidas."},
	}
}

const (
	ngDifficulty = iota
	ngProfession
	ngConfirm
	ngCancel
	ngCount
)

// NewGameState controla o modal de seleção de dificuldade e emprego.
type NewGameState struct {
	Difficulties []config.Difficulty
	Professions  []Profession
	DiffIdx      int
	ProfIdx      int
	Selected     int
}

// NewNewGameState cria o estado do modal de novo jogo.
func NewNewGameState(difficulties []config.Difficulty) *NewGameState {
	if len(difficulties) == 0 {
		difficulties = []config.Difficulty{
			{ID: "normal", Name: "Normal", Description: "Experiência equilibrada."},
		}
	}
	return &NewGameState{
		Difficulties: difficulties,
		Professions:  DefaultProfessions(),
		DiffIdx:      0,
		ProfIdx:      0,
		Selected:     ngDifficulty,
	}
}

// SelectedDifficulty retorna a dificuldade atualmente selecionada.
func (n *NewGameState) SelectedDifficulty() config.Difficulty {
	return n.Difficulties[n.DiffIdx]
}

// SelectedProfession retorna a profissão atualmente selecionada.
func (n *NewGameState) SelectedProfession() Profession {
	return n.Professions[n.ProfIdx]
}

// HandleKey processa navegação e confirmação no modal de novo jogo.
func (n *NewGameState) HandleKey(ev *tcell.EventKey) NewGameAction {
	if ev == nil {
		return NewGameNone
	}
	switch ev.Key() {
	case tcell.KeyUp:
		n.moveUp()
	case tcell.KeyDown:
		n.moveDown()
	case tcell.KeyLeft:
		n.cycle(-1)
	case tcell.KeyRight:
		n.cycle(1)
	case tcell.KeyEnter:
		if n.Selected == ngConfirm {
			return NewGameConfirm
		}
		if n.Selected == ngCancel {
			return NewGameCancel
		}
	case tcell.KeyEsc:
		return NewGameCancel
	case tcell.KeyRune:
		switch ev.Str() {
		case "w", "W":
			n.moveUp()
		case "s", "S":
			n.moveDown()
		case "a", "A":
			n.cycle(-1)
		case "d", "D":
			n.cycle(1)
		case " ":
			if n.Selected == ngConfirm {
				return NewGameConfirm
			}
			if n.Selected == ngCancel {
				return NewGameCancel
			}
		case "q", "Q":
			return NewGameCancel
		}
	}
	return NewGameNone
}

func (n *NewGameState) moveUp() {
	n.Selected--
	if n.Selected < 0 {
		n.Selected = ngCount - 1
	}
}

func (n *NewGameState) moveDown() {
	n.Selected++
	if n.Selected >= ngCount {
		n.Selected = 0
	}
}

func (n *NewGameState) cycle(delta int) {
	switch n.Selected {
	case ngDifficulty:
		n.DiffIdx = (n.DiffIdx + delta + len(n.Difficulties)) % len(n.Difficulties)
	case ngProfession:
		n.ProfIdx = (n.ProfIdx + delta + len(n.Professions)) % len(n.Professions)
	}
}

// RenderNewGameModal desenha o modal de novo jogo centralizado sobre o menu.
func RenderNewGameModal(s tcell.Screen, state *NewGameState, width, height int) {
	if s == nil || state == nil || width <= 0 || height <= 0 {
		return
	}

	theme := DefaultTheme()

	modalW := 60
	if modalW > width-4 {
		modalW = width - 4
	}
	modalH := 15
	if modalH > height-2 {
		modalH = height - 2
	}
	x := (width - modalW) / 2
	y := (height - modalH) / 2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}

	// Limpa o fundo do modal
	for row := y; row < y+modalH && row < height; row++ {
		for col := x; col < x+modalW && col < width; col++ {
			s.Put(col, row, " ", theme.Base)
		}
	}

	DrawBox(s, x, y, modalW, modalH, theme.Title)
	DrawCentered(s, y+1, width, theme.Title, "NOVO JOGO")

	rowStyle := func(idx int) tcell.Style {
		if state.Selected == idx {
			return theme.Selected
		}
		return theme.Base
	}

	diff := state.SelectedDifficulty()
	prof := state.SelectedProfession()

	DrawCentered(s, y+3, width, rowStyle(ngDifficulty), fmt.Sprintf("  Dificuldade: < %s >  ", diff.Name))
	DrawCentered(s, y+4, width, theme.Hint, diff.Description)

	DrawCentered(s, y+6, width, rowStyle(ngProfession), fmt.Sprintf("  Emprego: < %s >  ", prof.Name))
	DrawCentered(s, y+7, width, theme.Hint, prof.Description)

	confirmLabel := "  Começar Jornada  "
	if state.Selected == ngConfirm {
		confirmLabel = "> Começar Jornada <"
	}
	cancelLabel := "  Voltar  "
	if state.Selected == ngCancel {
		cancelLabel = "> Voltar <"
	}

	DrawCentered(s, y+10, width, rowStyle(ngConfirm), confirmLabel)
	DrawCentered(s, y+11, width, rowStyle(ngCancel), cancelLabel)

	DrawCentered(s, y+modalH-2, width, theme.Hint, "↑/↓: navegar • ←/→: escolher • Enter: confirmar")
}
