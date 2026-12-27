package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

const (
	// WorldWidth e WorldHeight definem o tamanho fixo de todos os mapas.
	WorldWidth  = 4000
	WorldHeight = 4000
)

// GameAction representa o resultado de uma tecla na tela principal de jogo.
type GameAction int

const (
	GameNone GameAction = iota
	GameBackToMenu
)

type worldObj struct {
	X, Y int
	Kind string
}

// GameState controla o estado da tela principal de jogo.
type GameState struct {
	Name         string
	ProfessionID string
	Level        int
	HP           int
	MaxHP        int
	Gold         int
	PowerInput   string
	PlayerX      float64
	PlayerY      float64
	VelX         float64
	VelY         float64
	CamX         float64
	CamY         float64
	holdUp       time.Duration
	holdDown     time.Duration
	holdLeft     time.Duration
	holdRight    time.Duration
	padX         float64
	padY         float64
	Objects      []worldObj
}

// SetGamepadAxis define os eixos analógicos (-1.0 a 1.0) vindos do joystick.
func (g *GameState) SetGamepadAxis(x, y float64) {
	g.padX = x
	g.padY = y
}

// NewGamePlayState cria o estado inicial da tela de jogo.
func NewGamePlayState(name, professionID string, level, gold int, powerInput string) *GameState {
	if name == "" {
		name = "Aventureiro"
	}
	if professionID == "" {
		professionID = "clt"
	}
	if level < 1 {
		level = 1
	}
	objs := []worldObj{
		{X: WorldWidth/2 + 6, Y: WorldHeight/2, Kind: "slime"},
		{X: WorldWidth/2 - 10, Y: WorldHeight/2 + 4, Kind: "slime"},
		{X: WorldWidth/2 + 16, Y: WorldHeight/2 - 6, Kind: "slime"},
	}
	return &GameState{
		Name:         name,
		ProfessionID: professionID,
		Level:        level,
		HP:           100,
		MaxHP:        100,
		Gold:         gold,
		PowerInput:   powerInput,
		PlayerX:      float64(WorldWidth / 2),
		PlayerY:      float64(WorldHeight / 2),
		CamX:         float64(WorldWidth / 2),
		CamY:         float64(WorldHeight / 2),
		Objects:      objs,
	}
}

// HandleKey processa movimento (incluindo diagonal) no mapa e retorno ao menu.
func (g *GameState) HandleKey(ev *tcell.EventKey) GameAction {
	if ev == nil {
		return GameNone
	}
	const holdDuration = 300 * time.Millisecond
	switch ev.Key() {
	case tcell.KeyEsc:
		return GameBackToMenu
	case tcell.KeyUp:
		g.holdUp = holdDuration
	case tcell.KeyDown:
		g.holdDown = holdDuration
	case tcell.KeyLeft:
		g.holdLeft = holdDuration
	case tcell.KeyRight:
		g.holdRight = holdDuration
	case tcell.KeyRune:
		switch ev.Str() {
		case "w", "W", "8":
			g.holdUp = holdDuration
		case "s", "S", "2":
			g.holdDown = holdDuration
		case "a", "A", "4":
			g.holdLeft = holdDuration
		case "d", "D", "6":
			g.holdRight = holdDuration
		case "7":
			g.holdUp = holdDuration
			g.holdLeft = holdDuration
		case "9":
			g.holdUp = holdDuration
			g.holdRight = holdDuration
		case "1":
			g.holdDown = holdDuration
			g.holdLeft = holdDuration
		case "3":
			g.holdDown = holdDuration
			g.holdRight = holdDuration
		}
	}
	return GameNone
}

// Update atualiza posição e câmera com interpolação suave a 60 FPS.
func (g *GameState) Update(dt time.Duration) {
	sec := dt.Seconds()
	if sec <= 0 || sec > 0.1 {
		sec = 1.0 / 60.0
	}

	decayTimer := func(t *time.Duration) {
		if *t > dt {
			*t -= dt
		} else {
			*t = 0
		}
	}

	var dx, dy float64
	if g.holdLeft > 0 {
		dx -= 1
	}
	if g.holdRight > 0 {
		dx += 1
	}
	if g.holdUp > 0 {
		dy -= 1
	}
	if g.holdDown > 0 {
		dy += 1
	}
	decayTimer(&g.holdUp)
	decayTimer(&g.holdDown)
	decayTimer(&g.holdLeft)
	decayTimer(&g.holdRight)

	// Soma o analógico/D-pad do joystick quando estiver ativo
	if math.Abs(g.padX) > 0 || math.Abs(g.padY) > 0 {
		dx += g.padX
		dy += g.padY
	}

	// Normaliza movimento combinado se passar de 1.0
	mag := math.Hypot(dx, dy)
	if mag > 1.0 {
		dx /= mag
		dy /= mag
	}

	const speed = 14.0
	targetVX := dx * speed * 1.4
	targetVY := dy * speed
	accel := 1.0 - math.Exp(-18.0*sec)
	g.VelX += (targetVX - g.VelX) * accel
	g.VelY += (targetVY - g.VelY) * accel

	g.PlayerX += g.VelX * sec
	g.PlayerY += g.VelY * sec

	if math.Abs(g.VelX) < 0.05 && targetVX == 0 {
		g.VelX = 0
	}
	if math.Abs(g.VelY) < 0.05 && targetVY == 0 {
		g.VelY = 0
	}

	if g.PlayerX < 0 {
		g.PlayerX = 0
		g.VelX = 0
	}
	if g.PlayerX >= float64(WorldWidth) {
		g.PlayerX = float64(WorldWidth - 1)
		g.VelX = 0
	}
	if g.PlayerY < 0 {
		g.PlayerY = 0
		g.VelY = 0
	}
	if g.PlayerY >= float64(WorldHeight) {
		g.PlayerY = float64(WorldHeight - 1)
		g.VelY = 0
	}

	// Câmera acompanha suavemente o jogador
	follow := 1.0 - math.Exp(-14.0*sec)
	g.CamX += (g.PlayerX - g.CamX) * follow
	g.CamY += (g.PlayerY - g.CamY) * follow
}

// RenderGame renderiza a câmera centrada no jogador à esquerda e o painel do personagem à direita.
func RenderGame(s tcell.Screen, state *GameState, width, height int) {
	if s == nil || state == nil || width <= 0 || height <= 0 {
		return
	}
	theme := DefaultTheme()

	panelW := 30
	if width < 74 {
		panelW = 26
	}
	if width < 60 {
		panelW = 24
	}
	if panelW > width/2 {
		panelW = width / 2
	}
	arenaW := width - panelW
	if arenaW < 10 {
		arenaW = 10
		panelW = width - arenaW
	}

	grassStyle := tcell.StyleDefault.Foreground(color.NewRGBColor(86, 185, 92)).Background(color.Reset)
	groundDot := tcell.StyleDefault.Foreground(color.NewRGBColor(42, 68, 44)).Background(color.Reset)
	treeLeaf := tcell.StyleDefault.Foreground(color.NewRGBColor(48, 148, 62)).Background(color.Reset)
	treeTrunk := tcell.StyleDefault.Foreground(color.NewRGBColor(120, 82, 46)).Background(color.Reset)
	enemyStyle := tcell.StyleDefault.Foreground(color.NewRGBColor(235, 95, 95)).Background(color.Reset)
	borderStyle := tcell.StyleDefault.Foreground(color.NewRGBColor(120, 100, 68)).Background(color.Reset)

	// Área de jogo (esquerda) — câmera sempre centrada no jogador
	DrawBox(s, 0, 0, arenaW, height, theme.Farm)
	DrawText(s, 2, 0, theme.Title, " Planície Inicial ")

	innerW := arenaW - 2
	innerH := height - 2
	camX := int(math.Round(state.CamX)) - innerW/2
	camY := int(math.Round(state.CamY)) - innerH/2

	// Chão e limites reais do mapa visíveis dentro da câmera
	for sy := 0; sy < innerH; sy++ {
		wy := camY + sy
		for sx := 0; sx < innerW; sx++ {
			wx := camX + sx
			px, py := 1+sx, 1+sy
			if wx < 0 || wx >= WorldWidth || wy < 0 || wy >= WorldHeight {
				s.Put(px, py, " ", tcell.StyleDefault)
				continue
			}
			if wx == 0 || wx == WorldWidth-1 || wy == 0 || wy == WorldHeight-1 {
				s.Put(px, py, "▒", borderStyle)
			} else {
				h := uint32(wx*374761393 + wy*668265263)
				h = (h ^ (h >> 13)) * 1274126177
				v := (h ^ (h >> 16)) % 100
				switch {
				case v == 0 && px+2 < arenaW-1 && py >= 2:
					DrawText(s, px, py-1, treeLeaf, "▓▒▓")
					DrawText(s, px+1, py, treeTrunk, "│")
				case v < 5:
					s.Put(px, py, "w", grassStyle)
				case (wx+wy*3)%7 == 0:
					s.Put(px, py, "·", groundDot)
				}
			}
		}
	}

	// Objetos e inimigos do mapa (apenas o que cai dentro da viewport)
	for _, obj := range state.Objects {
		sx := obj.X - camX
		sy := obj.Y - camY
		px, py := 1+sx, 1+sy
		switch obj.Kind {
		case "tree":
			if px >= 1 && px+2 < arenaW-1 && py >= 2 && py < height-1 {
				DrawText(s, px, py-1, treeLeaf, "▓▒▓")
				DrawText(s, px+1, py, treeTrunk, "│")
			}
		case "grass":
			if px >= 1 && px < arenaW-1 && py >= 1 && py < height-1 {
				DrawText(s, px, py, grassStyle, "w")
			}
		case "slime":
			if px >= 1 && px+4 < arenaW-1 && py >= 1 && py+1 < height-1 {
				DrawText(s, px, py, enemyStyle, "(o_o)")
				DrawText(s, px, py+1, theme.Hint, "Slime")
			}
		}
	}

	// Jogador sempre desenhado no centro da área visível
	centerX := 1 + innerW/2
	centerY := 1 + innerH/2
	if centerX >= 1 && centerX < arenaW-1 && centerY >= 1 && centerY < height-1 {
		DrawText(s, centerX, centerY, theme.Accent, "@")
	}

	// Painel lateral direito (personagem maior + informações)
	panelX := arenaW
	DrawBox(s, panelX, 0, panelW, height, theme.Title)
	DrawText(s, panelX+2, 0, theme.Title, " Personagem ")

	// Retrato alto e esguio do personagem (pronto para exibir equipamentos)
	spriteX := panelX + (panelW-11)/2
	spriteY := 2
	infoY := spriteY + 13
	if spriteY+12 < height-6 && panelW >= 18 {
		DrawText(s, spriteX, spriteY, theme.Accent, "   .---.   ")
		DrawText(s, spriteX, spriteY+1, theme.Base, "  /o   o\\  ")
		DrawText(s, spriteX, spriteY+2, theme.Base, "  \\  -  /  ")
		DrawText(s, spriteX, spriteY+3, theme.Base, "   '---'   ")
		DrawText(s, spriteX, spriteY+4, theme.Base, "    | |    ")
		DrawText(s, spriteX, spriteY+5, theme.Base, "  _/___\\_  ")
		DrawText(s, spriteX, spriteY+6, theme.Base, " / |   | \\ ")
		DrawText(s, spriteX, spriteY+7, theme.Base, " | |   | | ")
		DrawText(s, spriteX, spriteY+8, theme.Base, " o       o ")
		DrawText(s, spriteX+4, spriteY+8, theme.Farm, "[*]")
		DrawText(s, spriteX, spriteY+9, theme.Base, "   |   |   ")
		DrawText(s, spriteX, spriteY+10, theme.Base, "   | | |   ")
		DrawText(s, spriteX, spriteY+11, theme.Base, "  _| |_|_  ")
	} else {
		spriteX = panelX + (panelW-7)/2
		infoY = spriteY + 6
		if spriteY+5 < height-6 {
			DrawText(s, spriteX, spriteY, theme.Accent, "  ___  ")
			DrawText(s, spriteX, spriteY+1, theme.Base, " (o o) ")
			DrawText(s, spriteX, spriteY+2, theme.Base, " /| |\\ ")
			DrawText(s, spriteX, spriteY+3, theme.Farm, "  [*]  ")
			DrawText(s, spriteX, spriteY+4, theme.Base, "  / \\  ")
		}
	}

	if infoY >= height-2 {
		infoY = 2
	}
	line := func(label, value string, st tcell.Style) {
		if infoY < height-2 {
			text := fmt.Sprintf("%s: %s", label, value)
			maxLen := panelW - 4
			if len(text) > maxLen && maxLen > 3 {
				text = text[:maxLen-1] + "…"
			}
			DrawText(s, panelX+2, infoY, st, text)
			infoY++
		}
	}

	line("Nome", state.Name, theme.Base)
	line("Classe", strings.ToUpper(state.ProfessionID), theme.Accent)
	line("Nível", fmt.Sprintf("%d", state.Level), theme.Title)
	line("Ouro", fmt.Sprintf("%d", state.Gold), theme.Title)
	line("Pos", fmt.Sprintf("%d,%d", int(math.Round(state.PlayerX)), int(math.Round(state.PlayerY))), theme.Hint)

	// Barra de HP
	if infoY+1 < height-2 {
		hpRatio := 0.0
		if state.MaxHP > 0 {
			hpRatio = float64(state.HP) / float64(state.MaxHP)
		}
		barW := panelW - 10
		if barW < 4 {
			barW = 4
		}
		filled := int(hpRatio * float64(barW))
		if filled < 0 {
			filled = 0
		}
		if filled > barW {
			filled = barW
		}
		bar := strings.Repeat("█", filled) + strings.Repeat("░", barW-filled)
		DrawText(s, panelX+2, infoY, theme.Danger, fmt.Sprintf("HP %s", bar))
		infoY++
		DrawText(s, panelX+2, infoY, theme.Hint, fmt.Sprintf("   %d/%d", state.HP, state.MaxHP))
		infoY++
	}

	line("Poder", "Sal/Açúcar", theme.Hint)

	if height > 4 {
		DrawText(s, panelX+2, height-3, theme.Hint, "WASD/Setas: mover")
		DrawText(s, panelX+2, height-2, theme.Hint, "ESC: menu")
	}
}
