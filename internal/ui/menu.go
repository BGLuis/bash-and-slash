package ui

import (
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

// MenuAction representa a ação escolhida no menu inicial.
type MenuAction int

const (
	MenuNone MenuAction = iota
	MenuStart
	MenuContinue
	MenuOptions
	MenuQuit
)

// MenuItem representa uma opção exibida no menu.
type MenuItem struct {
	Action MenuAction
	Label  string
}

// MenuState armazena o estado de navegação do menu inicial.
type MenuState struct {
	HasSave  bool
	Selected int
	Items    []MenuItem
}

var fullTitleArt = []string{
	` ____    _    ____  _   _    ___    ____  _        _    ____  _   _ `,
	`| __ )  / \  / ___|| | | |  ( _ )  / ___|| |      / \  / ___|| | | |`,
	`|  _ \ / _ \ \___ \| |_| |  / _ \/\\___ \| |     / _ \ \___ \| |_| |`,
	`| |_) / ___ \ ___) |  _  | | (_>  <___) | |___ / ___ \ ___) |  _  |`,
	`|____/_/   \_\____/|_| |_|  \___/\/____/|_____/_/   \_\____/|_| |_|`,
}

var compactTitleArt = []string{
	"╔════════════════════════════════════════╗",
	"║             BASH AND SLASH             ║",
	"║        Isekai Rural de Terminal        ║",
	"╚════════════════════════════════════════╝",
}

type styledLine struct {
	text string
	role string
}

var coverSceneFrames = [][]styledLine{
	{
		{text: `      .-"""-.          o          /\  /\      `, role: "mystic"},
		{text: `     / ░(@)░ \      --/|\--      (  )(  )     `, role: "base"},
		{text: `    | ▒portal▒ |      / \       /| o  o |\    `, role: "danger"},
		{text: `  ww \ ░___░ / wwww  [===]  ww / |  ^^  | \ ww`, role: "farm"},
		{text: `vvvvvv'-----'vvvvvvvvvvvvvvvvvvv'--------'vvvv`, role: "farm"},
	},
	{
		{text: `      .-"""-.          o          /\  /\      `, role: "mystic"},
		{text: `     / ▒(@)▒ \      --/|\--      (  )(  )     `, role: "base"},
		{text: `    | ▓portal▓ |      / \       /| o  o |\    `, role: "danger"},
		{text: `  ww \ ▒___▒ / wwww  [===]  ww / |  ^^  | \ ww`, role: "farm"},
		{text: `vvvvvv'-----'vvvvvvvvvvvvvvvvvvv'--------'vvvv`, role: "farm"},
	},
	{
		{text: `      .-"""-.          o          /\  /\      `, role: "mystic"},
		{text: `     / ▓(@)▓ \      --/|\--      (  )(  )     `, role: "base"},
		{text: `    | ▒portal▒ |      / \       /| o  o |\    `, role: "danger"},
		{text: `  ww \ ▓___▓ / wwww  [===]  ww / |  ^^  | \ ww`, role: "farm"},
		{text: `vvvvvv'-----'vvvvvvvvvvvvvvvvvvv'--------'vvvv`, role: "farm"},
	},
}

var titleGradient = []tcell.Style{
	tcell.StyleDefault.Foreground(color.NewRGBColor(255, 240, 150)).Background(color.Reset).Bold(true),
	tcell.StyleDefault.Foreground(color.NewRGBColor(255, 224, 102)).Background(color.Reset).Bold(true),
	tcell.StyleDefault.Foreground(color.NewRGBColor(250, 198, 72)).Background(color.Reset).Bold(true),
	tcell.StyleDefault.Foreground(color.NewRGBColor(242, 168, 52)).Background(color.Reset).Bold(true),
	tcell.StyleDefault.Foreground(color.NewRGBColor(228, 134, 42)).Background(color.Reset).Bold(true),
}

// NewMenuState cria o estado inicial do menu.
// Quando hasSave é verdadeiro, inclui a opção "Continuar".
func NewMenuState(hasSave bool) *MenuState {
	items := []MenuItem{
		{Action: MenuStart, Label: "Iniciar"},
	}
	if hasSave {
		items = append(items, MenuItem{Action: MenuContinue, Label: "Continuar"})
	}
	items = append(items,
		MenuItem{Action: MenuOptions, Label: "Opções"},
		MenuItem{Action: MenuQuit, Label: "Sair"},
	)
	return &MenuState{
		HasSave:  hasSave,
		Selected: 0,
		Items:    items,
	}
}

// MoveUp move a seleção para a opção anterior com wrap-around.
func (m *MenuState) MoveUp() {
	if len(m.Items) == 0 {
		return
	}
	m.Selected--
	if m.Selected < 0 {
		m.Selected = len(m.Items) - 1
	}
}

// MoveDown move a seleção para a próxima opção com wrap-around.
func (m *MenuState) MoveDown() {
	if len(m.Items) == 0 {
		return
	}
	m.Selected++
	if m.Selected >= len(m.Items) {
		m.Selected = 0
	}
}

// CurrentAction retorna a ação correspondente ao item selecionado.
func (m *MenuState) CurrentAction() MenuAction {
	if len(m.Items) == 0 || m.Selected < 0 || m.Selected >= len(m.Items) {
		return MenuNone
	}
	return m.Items[m.Selected].Action
}

// HandleKey processa uma tecla e retorna a ação disparada, se houver.
func (m *MenuState) HandleKey(ev *tcell.EventKey) MenuAction {
	if ev == nil {
		return MenuNone
	}
	switch ev.Key() {
	case tcell.KeyUp:
		m.MoveUp()
		return MenuNone
	case tcell.KeyDown:
		m.MoveDown()
		return MenuNone
	case tcell.KeyEnter:
		return m.CurrentAction()
	case tcell.KeyEsc:
		return MenuQuit
	case tcell.KeyRune:
		switch ev.Str() {
		case "w", "W":
			m.MoveUp()
			return MenuNone
		case "s", "S":
			m.MoveDown()
			return MenuNone
		case " ":
			return m.CurrentAction()
		case "q", "Q":
			return MenuQuit
		}
	}
	return MenuNone
}

// RenderMenu desenha a capa, a moldura, as opções e o rodapé do menu centralizados.
func RenderMenu(s tcell.Screen, state *MenuState, width, height int) {
	if s == nil || state == nil || width <= 0 || height <= 0 {
		return
	}

	theme := DefaultTheme()
	tick := int((time.Now().UnixMilli() / 220) & 0x7fffffff)

	// Fundo animado sutil (estrelas e névoa com blocos de sombreamento Unicode).
	if width >= 20 && height >= 10 {
		drawMenuBackdrop(s, width, height, tick)
	}

	// Moldura externa e detalhes ornamentais nos cantos quando há espaço.
	if width >= 4 && height >= 4 {
		DrawBox(s, 0, 0, width, height, theme.Border)
		if width >= 20 && height >= 10 {
			s.Put(0, 0, "╔", theme.Title)
			s.Put(width-1, 0, "╗", theme.Title)
			s.Put(0, height-1, "╚", theme.Title)
			s.Put(width-1, height-1, "╝", theme.Title)
		}
	}

	labels := make([]string, len(state.Items))
	for i, item := range state.Items {
		labels[i] = item.Label
	}

	if width >= 72 && height >= 24 {
		renderFullCover(s, theme, width, height, labels, state.Selected, tick)
	} else if width >= 44 && height >= 14 {
		renderCompactCover(s, theme, width, height, labels, state.Selected)
	} else {
		renderMinimalCover(s, theme, width, height, labels, state.Selected)
	}

	hint := "↑/↓ ou W/S: navegar | Enter/Espaço: selecionar | Q/Esc: sair"
	if width < 68 {
		hint = "↑/↓: mover | Enter: ok | Q: sair"
	}
	if height-2 >= 0 && width >= 20 {
		DrawCentered(s, height-2, width, theme.Hint, hint)
	}
}

func drawMenuBackdrop(s tcell.Screen, width, height, tick int) {
	shades := []string{"░", "▒", "░", " "}
	stars := []string{"·", "✦", "•", "·"}
	mistStyle := tcell.StyleDefault.Foreground(color.NewRGBColor(42, 52, 74)).Background(color.Reset)
	starDim := tcell.StyleDefault.Foreground(color.NewRGBColor(92, 108, 146)).Background(color.Reset)
	starBright := tcell.StyleDefault.Foreground(color.NewRGBColor(176, 198, 240)).Background(color.Reset)

	// Estrelas cintilantes determinísticas fora da área central do menu.
	for row := 2; row < height-3; row += 2 {
		for col := 3; col < width-3; col += 11 {
			h := (row*31 + col*17) & 0xff
			if h%3 != 0 {
				continue
			}
			phase := (tick + h) % 12
			if phase < 2 {
				s.Put(col, row, stars[h%len(stars)], starBright)
			} else if phase < 6 {
				s.Put(col, row, "·", starDim)
			}
		}
	}

	// Faixa sutil de névoa/brilho na base e no topo usando blocos ░▒.
	if height >= 14 {
		topRow := 1
		botRow := height - 3
		n := len(shades)
		for col := 2; col < width-2; col++ {
			idx := ((col+tick)%n + n) % n
			if shades[idx] != " " && (col%4 == 0) {
				s.Put(col, topRow, shades[idx], mistStyle)
			}
			idxBot := ((col-tick)%n + n) % n
			if shades[idxBot] != " " && (col%3 == 0) {
				s.Put(col, botRow, shades[idxBot], mistStyle)
			}
		}
	}
}

func styleForRole(theme Theme, role string) tcell.Style {
	switch role {
	case "mystic":
		return theme.Mystic
	case "danger":
		return theme.Danger
	case "farm":
		return theme.Farm
	case "accent":
		return theme.Accent
	default:
		return theme.Base
	}
}

func renderFullCover(s tcell.Screen, theme Theme, width, height int, labels []string, selected, tick int) {
	scene := coverSceneFrames[(tick/2)%len(coverSceneFrames)]
	sceneLines := make([]string, len(scene))
	for i, l := range scene {
		sceneLines[i] = l.text
	}
	paddedScene := PadLines(sceneLines)

	// Bloco: título (5) + subtítulo (1) + separador (1) + espaço (1) + cena (5) + espaço (1) + itens
	blockHeight := len(fullTitleArt) + 1 + 1 + 1 + len(paddedScene) + 1 + len(labels)
	y := (height - blockHeight) / 2
	if y < 1 {
		y = 1
	}

	for i, line := range PadLines(fullTitleArt) {
		if y+i < height {
			style := theme.Title
			if i < len(titleGradient) {
				style = titleGradient[i]
			}
			DrawCentered(s, y+i, width, style, line)
		}
	}
	y += len(fullTitleArt)

	if y < height {
		DrawCentered(s, y, width, theme.Accent, "✦  ISEKAI RURAL  |  UM RPG DE TERMINAL  ✦")
	}
	y++

	if y < height {
		DrawCentered(s, y, width, theme.Border, "──────────────────────────────────────────────")
	}
	y += 2

	for i, line := range paddedScene {
		if y+i < height {
			DrawCentered(s, y+i, width, styleForRole(theme, scene[i].role), line)
		}
	}
	y += len(paddedScene) + 1

	if y < height {
		DrawMenuItems(s, y, width, labels, selected, theme.Base, theme.Selected)
	}
}

func renderCompactCover(s tcell.Screen, theme Theme, width, height int, labels []string, selected int) {
	blockHeight := len(compactTitleArt) + 2 + len(labels)
	startY := (height - blockHeight) / 2
	if startY < 1 {
		startY = 1
	}

	for i, line := range PadLines(compactTitleArt) {
		if startY+i < height {
			DrawCentered(s, startY+i, width, theme.Title, line)
		}
	}

	menuStartY := startY + len(compactTitleArt) + 2
	if menuStartY < height {
		DrawMenuItems(s, menuStartY, width, labels, selected, theme.Base, theme.Selected)
	}
}

func renderMinimalCover(s tcell.Screen, theme Theme, width, height int, labels []string, selected int) {
	blockHeight := 1 + 1 + len(labels)
	startY := (height - blockHeight) / 2
	if startY < 0 {
		startY = 0
	}

	if startY < height {
		DrawCentered(s, startY, width, theme.Title, "BASH AND SLASH")
	}

	menuStartY := startY + 2
	if menuStartY < height {
		DrawMenuItems(s, menuStartY, width, labels, selected, theme.Base, theme.Selected)
	}
}
