package ui

import (
	"fmt"
	"strings"

	"github.com/BGLuis/bash-and-slash/internal/config"
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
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

	bgModal := color.NewRGBColor(18, 22, 34)
	borderGold := color.NewRGBColor(218, 178, 86)
	titleGold := color.NewRGBColor(255, 220, 120)
	textLight := color.NewRGBColor(225, 232, 245)
	textMuted := color.NewRGBColor(140, 152, 176)
	activeBg := color.NewRGBColor(44, 62, 102)
	activeFg := color.NewRGBColor(255, 238, 170)
	confirmBg := color.NewRGBColor(36, 92, 62)
	confirmFg := color.NewRGBColor(186, 255, 206)
	cancelBg := color.NewRGBColor(102, 42, 48)
	cancelFg := color.NewRGBColor(255, 202, 206)

	modalBase := theme.Base.Background(bgModal).Foreground(textLight)
	borderStyle := tcell.StyleDefault.Background(bgModal).Foreground(borderGold)
	titleStyle := tcell.StyleDefault.Background(bgModal).Foreground(titleGold).Bold(true)
	descStyle := tcell.StyleDefault.Background(bgModal).Foreground(textMuted)
	hintStyle := tcell.StyleDefault.Background(bgModal).Foreground(textMuted)
	activeStyle := tcell.StyleDefault.Background(activeBg).Foreground(activeFg).Bold(true)
	confirmActive := tcell.StyleDefault.Background(confirmBg).Foreground(confirmFg).Bold(true)
	cancelActive := tcell.StyleDefault.Background(cancelBg).Foreground(cancelFg).Bold(true)

	modalW := 64
	if modalW > width-4 {
		modalW = width - 4
	}
	modalH := 16
	if modalH > height-2 {
		modalH = height - 2
	}
	if modalW < 10 || modalH < 6 {
		return
	}
	x := (width - modalW) / 2
	y := (height - modalH) / 2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}

	// Limpa o fundo do modal com cor escura sólida
	for row := y; row < y+modalH && row < height; row++ {
		for col := x; col < x+modalW && col < width; col++ {
			s.Put(col, row, " ", modalBase)
		}
	}

	DrawBox(s, x, y, modalW, modalH, borderStyle)
	DrawCentered(s, y+1, width, titleStyle, "◆ NOVO JOGO ◆")

	innerW := modalW - 4
	startX := x + 2
	if innerW > 0 && y+2 < y+modalH-1 {
		sep := strings.Repeat("═", innerW)
		s.PutStrStyled(startX, y+2, sep, borderStyle)
	}

	fillRow := func(row int, style tcell.Style, text string) {
		if innerW <= 0 || row < y+1 || row >= y+modalH-1 {
			return
		}
		s.PutStrStyled(startX, row, fmt.Sprintf("%-*s", innerW, ""), style)
		if len([]rune(text)) > innerW {
			text = string([]rune(text)[:innerW])
		}
		DrawCentered(s, row, width, style, text)
	}

	diff := state.SelectedDifficulty()
	prof := state.SelectedProfession()

	diffStyle := modalBase
	diffText := fmt.Sprintf("  [ ] Dificuldade:  ◄ %s ►  ", diff.Name)
	if state.Selected == ngDifficulty {
		diffStyle = activeStyle
		diffText = fmt.Sprintf("► [x] Dificuldade:  ◄ %s ►  ", diff.Name)
	}
	fillRow(y+4, diffStyle, diffText)
	fillRow(y+5, descStyle, diff.Description)

	profStyle := modalBase
	profText := fmt.Sprintf("  [ ] Emprego:      ◄ %s ►  ", prof.Name)
	if state.Selected == ngProfession {
		profStyle = activeStyle
		profText = fmt.Sprintf("► [x] Emprego:      ◄ %s ►  ", prof.Name)
	}
	fillRow(y+7, profStyle, profText)
	fillRow(y+8, descStyle, prof.Description)

	if innerW > 0 && y+9 < y+modalH-1 {
		s.PutStrStyled(startX, y+9, strings.Repeat("─", innerW), borderStyle)
	}

	confirmStyle := modalBase
	confirmLabel := "  [ ] Começar Jornada  "
	if state.Selected == ngConfirm {
		confirmStyle = confirmActive
		confirmLabel = "► [x] Começar Jornada ◄"
	}
	cancelStyle := modalBase
	cancelLabel := "  [ ] Voltar  "
	if state.Selected == ngCancel {
		cancelStyle = cancelActive
		cancelLabel = "► [x] Voltar ◄"
	}

	fillRow(y+11, confirmStyle, confirmLabel)
	fillRow(y+12, cancelStyle, cancelLabel)

	fillRow(y+modalH-2, hintStyle, "W/S: navegar │ A/D: escolher │ Enter: confirmar │ Esc: voltar")
}
