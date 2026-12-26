package ui

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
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

	bgPanel := color.NewRGBColor(18, 22, 34)
	borderGold := color.NewRGBColor(218, 178, 86)
	titleGold := color.NewRGBColor(255, 220, 120)
	textLight := color.NewRGBColor(225, 232, 245)
	textMuted := color.NewRGBColor(140, 152, 176)
	activeBg := color.NewRGBColor(44, 62, 102)
	activeFg := color.NewRGBColor(255, 238, 170)
	backActiveBg := color.NewRGBColor(102, 42, 48)
	backActiveFg := color.NewRGBColor(255, 202, 206)
	barEmptyFg := color.NewRGBColor(54, 64, 86)

	borderStyle := tcell.StyleDefault.Background(bgPanel).Foreground(borderGold)
	titleStyle := tcell.StyleDefault.Background(bgPanel).Foreground(titleGold).Bold(true)
	baseStyle := theme.Base.Background(bgPanel).Foreground(textLight)
	activeStyle := tcell.StyleDefault.Background(activeBg).Foreground(activeFg).Bold(true)
	backActiveStyle := tcell.StyleDefault.Background(backActiveBg).Foreground(backActiveFg).Bold(true)
	hintStyle := tcell.StyleDefault.Foreground(textMuted)

	if width >= 4 && height >= 4 {
		DrawBox(s, 0, 0, width, height, theme.Border)
	}

	panelW := 54
	if panelW > width-4 {
		panelW = width - 4
	}
	panelH := 13
	if panelH > height-4 {
		panelH = height - 4
	}
	if panelW < 20 || panelH < 8 {
		return
	}

	panelX := (width - panelW) / 2
	panelY := (height - panelH) / 2
	if panelX < 1 {
		panelX = 1
	}
	if panelY < 1 {
		panelY = 1
	}

	for row := panelY; row < panelY+panelH && row < height; row++ {
		for col := panelX; col < panelX+panelW && col < width; col++ {
			s.Put(col, row, " ", baseStyle)
		}
	}
	DrawBox(s, panelX, panelY, panelW, panelH, borderStyle)
	DrawCentered(s, panelY+1, width, titleStyle, "◆ OPÇÕES ◆")

	innerW := panelW - 4
	innerX := panelX + 2
	if innerW > 0 {
		s.PutStrStyled(innerX, panelY+2, strings.Repeat("═", innerW), borderStyle)
	}

	rowStyle := func(idx int) tcell.Style {
		if state.Selected == idx {
			return activeStyle
		}
		return baseStyle
	}
	prefix := func(idx int) string {
		if state.Selected == idx {
			return "►"
		}
		return " "
	}

	rowY := panelY + 4

	// Idioma (apenas pt-BR por enquanto)
	langStyle := rowStyle(optLanguage)
	s.PutStrStyled(innerX, rowY, fmt.Sprintf("%-*s", innerW, ""), langStyle)
	s.PutStrStyled(innerX, rowY, fmt.Sprintf("%s %-12s ◄ %s ►", prefix(optLanguage), "Idioma:", state.Settings.Language), langStyle)

	// Volumes com barra em blocos █▓▒░ e cores RGB
	barW := 16
	if innerW < 42 {
		barW = innerW - 26
		if barW < 4 {
			barW = 4
		}
	}
	drawShadedBar := func(bx, by, w, val int, bg tcell.Color) {
		filledFloat := float64(w) * float64(val) / 100.0
		full := int(filledFloat)
		frac := filledFloat - float64(full)
		for i := 0; i < w; i++ {
			ratio := float64(i) / float64(w)
			fillColor := color.NewRGBColor(
				int32(70+ratio*160),
				int32(200-ratio*40),
				int32(110-ratio*50),
			)
			stFill := tcell.StyleDefault.Background(bg).Foreground(fillColor)
			stEmpty := tcell.StyleDefault.Background(bg).Foreground(barEmptyFg)
			switch {
			case i < full:
				s.Put(bx+i, by, "█", stFill)
			case i == full && frac >= 0.75:
				s.Put(bx+i, by, "▓", stFill)
			case i == full && frac >= 0.50:
				s.Put(bx+i, by, "▒", stFill)
			case i == full && frac >= 0.25:
				s.Put(bx+i, by, "░", stFill)
			default:
				s.Put(bx+i, by, "░", stEmpty)
			}
		}
	}

	volumes := []struct {
		idx   int
		label string
		val   int
	}{
		{optMusic, "Música:", state.Settings.MusicVolume},
		{optEnemies, "Inimigos:", state.Settings.EnemyVolume},
		{optDialogs, "Diálogos:", state.Settings.DialogVolume},
	}
	for i, item := range volumes {
		y := rowY + 2 + i
		st := rowStyle(item.idx)
		bg := bgPanel
		if state.Selected == item.idx {
			bg = activeBg
		}
		s.PutStrStyled(innerX, y, fmt.Sprintf("%-*s", innerW, ""), st)
		s.PutStrStyled(innerX, y, fmt.Sprintf("%s %-12s ", prefix(item.idx), item.label), st)
		drawShadedBar(innerX+15, y, barW, item.val, bg)
		s.PutStrStyled(innerX+16+barW, y, fmt.Sprintf("%3d%%", item.val), st)
	}

	if innerW > 0 && rowY+5 < panelY+panelH-1 {
		s.PutStrStyled(innerX, rowY+5, strings.Repeat("─", innerW), borderStyle)
	}

	// Botão Voltar
	backStyle := baseStyle
	backLabel := "  [ ] Voltar  "
	if state.Selected == optBack {
		backStyle = backActiveStyle
		backLabel = "► [x] Voltar ◄"
	}
	backY := rowY + 6
	if backY < panelY+panelH-1 {
		s.PutStrStyled(innerX, backY, fmt.Sprintf("%-*s", innerW, ""), backStyle)
		DrawCentered(s, backY, width, backStyle, backLabel)
	}

	hint := "W/S: navegar │ A/D: ajustar │ Esc/Q: voltar"
	if height-2 >= 0 {
		DrawCentered(s, height-2, width, hintStyle, hint)
	}
}
