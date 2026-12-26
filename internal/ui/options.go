package ui

import (
	"fmt"

	"github.com/gdamore/tcell/v3"
)

// OptionsAction representa a ação disparada no menu de opções.
type OptionsAction int

const (
	OptionsNone OptionsAction = iota
	OptionsChanged
	OptionsBack
)

// Settings armazena as configurações editáveis do jogo.
type Settings struct {
	Language     string
	MusicVolume  int
	EnemyVolume  int
	DialogVolume int
}

// DefaultSettings retorna os valores padrão das configurações.
func DefaultSettings() Settings {
	return Settings{
		Language:     "pt-BR",
		MusicVolume:  80,
		EnemyVolume:  80,
		DialogVolume: 80,
	}
}

// OptionsState controla o menu de opções.
type OptionsState struct {
	Settings Settings
	Selected int
}

const (
	optLanguage = iota
	optMusic
	optEnemies
	optDialogs
	optBack
	optCount
)

const volumeStep = 5

// NewOptionsState cria o estado do menu de opções.
func NewOptionsState(s Settings) *OptionsState {
	if s.Language == "" {
		s.Language = "pt-BR"
	}
	return &OptionsState{
		Settings: s,
		Selected: 0,
	}
}

func clampVolume(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

// HandleKey processa navegação e ajustes no menu de opções.
func (o *OptionsState) HandleKey(ev *tcell.EventKey) OptionsAction {
	if ev == nil {
		return OptionsNone
	}
	switch ev.Key() {
	case tcell.KeyUp:
		o.moveUp()
		return OptionsNone
	case tcell.KeyDown:
		o.moveDown()
		return OptionsNone
	case tcell.KeyLeft:
		return o.adjust(-volumeStep)
	case tcell.KeyRight:
		return o.adjust(volumeStep)
	case tcell.KeyEnter:
		if o.Selected == optBack {
			return OptionsBack
		}
		return OptionsNone
	case tcell.KeyEsc:
		return OptionsBack
	case tcell.KeyRune:
		switch ev.Str() {
		case "w", "W":
			o.moveUp()
		case "s", "S":
			o.moveDown()
		case "a", "A":
			return o.adjust(-volumeStep)
		case "d", "D":
			return o.adjust(volumeStep)
		case "q", "Q":
			return OptionsBack
		}
	}
	return OptionsNone
}

func (o *OptionsState) moveUp() {
	o.Selected--
	if o.Selected < 0 {
		o.Selected = optCount - 1
	}
}

func (o *OptionsState) moveDown() {
	o.Selected++
	if o.Selected >= optCount {
		o.Selected = 0
	}
}

func (o *OptionsState) adjust(delta int) OptionsAction {
	switch o.Selected {
	case optMusic:
		o.Settings.MusicVolume = clampVolume(o.Settings.MusicVolume + delta)
		return OptionsChanged
	case optEnemies:
		o.Settings.EnemyVolume = clampVolume(o.Settings.EnemyVolume + delta)
		return OptionsChanged
	case optDialogs:
		o.Settings.DialogVolume = clampVolume(o.Settings.DialogVolume + delta)
		return OptionsChanged
	}
	return OptionsNone
}

// RenderOptions desenha o menu de opções reutilizando os componentes de UI.
func RenderOptions(s tcell.Screen, state *OptionsState, width, height int) {
	if s == nil || state == nil || width <= 0 || height <= 0 {
		return
	}

	theme := DefaultTheme()

	if width >= 4 && height >= 4 {
		DrawBox(s, 0, 0, width, height, theme.Border)
	}

	startY := (height - 10) / 2
	if startY < 1 {
		startY = 1
	}

	DrawCentered(s, startY, width, theme.Title, "OPÇÕES")

	panelW := 46
	if panelW > width-4 {
		panelW = width - 4
	}
	panelX := (width - panelW) / 2
	if panelX < 1 {
		panelX = 1
	}

	rowY := startY + 2
	rowStyle := func(idx int) tcell.Style {
		if state.Selected == idx {
			return theme.Selected
		}
		return theme.Base
	}

	// Idioma (apenas pt-BR por enquanto)
	DrawText(s, panelX, rowY, rowStyle(optLanguage), fmt.Sprintf("  Idioma:             < %s >  ", state.Settings.Language))

	// Volumes com barra reutilizável DrawBar
	volumes := []struct {
		idx   int
		label string
		val   int
	}{
		{optMusic, "Música:          ", state.Settings.MusicVolume},
		{optEnemies, "Inimigos:        ", state.Settings.EnemyVolume},
		{optDialogs, "Diálogos:        ", state.Settings.DialogVolume},
	}
	for i, item := range volumes {
		y := rowY + 2 + i
		DrawText(s, panelX, y, rowStyle(item.idx), "  "+item.label)
		DrawBar(s, panelX+19, y, 16, float64(item.val)/100.0, theme.BarFill, theme.BarEmpty)
		DrawText(s, panelX+36, y, rowStyle(item.idx), fmt.Sprintf(" %3d%%  ", item.val))
	}

	// Botão Voltar
	backLabel := "  Voltar  "
	if state.Selected == optBack {
		backLabel = "> Voltar <"
	}
	DrawCentered(s, rowY+6, width, rowStyle(optBack), backLabel)

	hint := "↑/↓: navegar  •  ←/→ ou A/D: ajustar  •  Esc/Q: voltar"
	if height-2 >= 0 {
		DrawCentered(s, height-2, width, theme.Hint, hint)
	}
}
