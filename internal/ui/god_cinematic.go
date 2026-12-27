package ui

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

// GodCinematicAction representa o resultado do tick ou tecla na cinemática com Deus.
type GodCinematicAction int

const (
	GodCinematicNone GodCinematicAction = iota
	GodCinematicDone
)

// GodPhase define cada etapa da cinemática do Ato 1.
type GodPhase int

const (
	GodPhaseReveal GodPhase = iota
	GodPhaseDialogue
	GodPhaseInput
	GodPhaseAnalyze
	GodPhaseAfterDialogue
	GodPhaseFall
	GodPhaseLanding
	GodPhaseDone
)

type cinematicLine struct {
	Speaker string
	Text    string
}

var fallCredits = []string{
	"BASH AND SLASH",
	"",
	"Direção & Roteiro",
	"BGLuis",
	"",
	"Arte ASCII & Terminal 60 FPS",
	"tcell/v3 + half-blocks",
	"",
	"Persistência",
	"SQLite (Go puro)",
	"",
	"Desafio",
	"CLI Dungeon",
	"",
	"Obrigado por jogar!",
}

// GodCinematicState controla o estado da cinemática com Deus.
type GodCinematicState struct {
	Phase          GodPhase
	Timer          time.Duration
	PhaseTime      time.Duration
	DialogueIndex  int
	DialogueChars  int
	PlayerInput    string
	ProfessionID   string
	Dialogs        map[string]string
	RevealProgress float64
	FallProgress   float64
	ShakeX         int
	ShakeY         int
	Flash          bool
}

// NewGodCinematicState cria o estado inicial da cinemática.
func NewGodCinematicState() *GodCinematicState {
	return &GodCinematicState{
		Phase:        GodPhaseReveal,
		ProfessionID: "clt",
		Dialogs:      map[string]string{},
	}
}

// Reset reinicia a cinemática com a profissão e os diálogos informados.
func (g *GodCinematicState) Reset() {
	g.Phase = GodPhaseReveal
	g.Timer = 0
	g.PhaseTime = 0
	g.DialogueIndex = 0
	g.DialogueChars = 0
	g.PlayerInput = ""
	g.RevealProgress = 0
	g.FallProgress = 0
	g.ShakeX = 0
	g.ShakeY = 0
	g.Flash = false
}

// Configure define a profissão escolhida e o mapa de diálogos de god_intro.json.
func (g *GodCinematicState) Configure(professionID string, dialogs map[string]string) {
	if professionID != "" {
		g.ProfessionID = professionID
	}
	if dialogs != nil {
		g.Dialogs = dialogs
	}
}

func (g *GodCinematicState) text(key, fallback string) string {
	if g.Dialogs != nil {
		if v, ok := g.Dialogs[key]; ok && v != "" {
			return v
		}
	}
	return fallback
}

func (g *GodCinematicState) preInputLines() []cinematicLine {
	deathKey := "death_" + g.ProfessionID
	deathFallback := "Eu... eu tava no ônibus indo pro trabalho!"
	return []cinematicLine{
		{Speaker: "Você", Text: g.text(deathKey, deathFallback)},
		{Speaker: "Deus", Text: g.text("god_doesnt_matter", "Tanto faz. Você tá morto agora. Escolhe um poder logo.")},
		{Speaker: "Você", Text: g.text("player_ask_name", "Espera... você não deveria perguntar pelo menos o meu nome?")},
		{Speaker: "Deus", Text: g.text("god_name_doesnt_matter", "Também não importa. Pode escolher qualquer poder.")},
		{Speaker: "Você", Text: g.text("player_anything", "Qualquer coisa... mesmo?")},
		{Speaker: "Deus", Text: g.text("god_just_go", "Sim, sim. Só vai logo.")},
	}
}

func (g *GodCinematicState) postInputLines() []cinematicLine {
	power := strings.TrimSpace(g.PlayerInput)
	if power == "" {
		return []cinematicLine{
			{Speaker: "Você", Text: g.text("player_empty_ask_god", "Olha... você é Deus, né? Provavelmente iria fazer uma escolha bem melhor do que eu.")},
			{Speaker: "Deus", Text: g.text("god_empty_ponder", "Hmm... justo. Deixa eu pensar...")},
			{Speaker: "Deus", Text: g.text("god_random_power", "Pronto! Seu poder será: Diferenciar sal do açúcar apenas pelo olhar!")},
			{Speaker: "Você", Text: g.text("player_empty_question", "Sério isso?! Eu deixei na sua mão e você me dá ISSO?!")},
			{Speaker: "Deus", Text: g.text("god_really", "Sério?")},
			{Speaker: "Você", Text: g.text("player_empty_repeat", "Você é Deus! Podia ter me dado qualquer coisa útil!")},
			{Speaker: "Deus", Text: g.text("god_dont_care", "Verdade... EU NÃO DOU A MÍNIMA!")},
		}
	}
	repeatTpl := g.text("player_repeat", "Eu pedi: %s!")
	return []cinematicLine{
		{Speaker: "Deus", Text: g.text("god_random_power", "Pronto! Seu poder será: Diferenciar sal do açúcar apenas pelo olhar!")},
		{Speaker: "Você", Text: g.text("player_question", "Que?! Por que isso?! Isso não foi o que eu escolhi!")},
		{Speaker: "Deus", Text: g.text("god_really", "Sério?")},
		{Speaker: "Você", Text: fmt.Sprintf(repeatTpl, power)},
		{Speaker: "Deus", Text: g.text("god_dont_care", "Verdade... EU NÃO DOU A MÍNIMA!")},
	}
}

func (g *GodCinematicState) currentLines() []cinematicLine {
	if g.Phase == GodPhaseAfterDialogue {
		return g.postInputLines()
	}
	return g.preInputLines()
}

// Update avança timers e animações a 60 FPS.
func (g *GodCinematicState) Update(dt time.Duration) GodCinematicAction {
	g.Timer += dt
	g.PhaseTime += dt
	g.ShakeX = 0
	g.ShakeY = 0
	g.Flash = false

	switch g.Phase {
	case GodPhaseReveal:
		g.RevealProgress = float64(g.PhaseTime) / float64(2*time.Second)
		if g.RevealProgress >= 1 {
			g.RevealProgress = 1
			g.Phase = GodPhaseDialogue
			g.PhaseTime = 0
			g.DialogueIndex = 0
			g.DialogueChars = 0
		}

	case GodPhaseDialogue, GodPhaseAfterDialogue:
		lines := g.currentLines()
		if g.DialogueIndex < len(lines) {
			total := utf8.RuneCountInString(lines[g.DialogueIndex].Text)
			target := int(g.PhaseTime / (25 * time.Millisecond))
			if target > total {
				target = total
			}
			if target > g.DialogueChars {
				g.DialogueChars = target
			}
			// Tremor leve e flash breve apenas na fala final ("EU NÃO DOU A MÍNIMA!")
			if g.Phase == GodPhaseAfterDialogue && g.DialogueIndex == len(lines)-1 {
				if g.PhaseTime < 180*time.Millisecond {
					g.Flash = true
				}
				if g.PhaseTime < 500*time.Millisecond {
					if (int(g.PhaseTime/(50*time.Millisecond)) % 2) == 0 {
						g.ShakeX = 1
					} else {
						g.ShakeX = -1
					}
				}
			}
		}

	case GodPhaseAnalyze:
		// Aguarda Enter do usuário para avançar.

	case GodPhaseFall:
		g.FallProgress = float64(g.PhaseTime) / float64(10*time.Second)
		if g.FallProgress >= 1 {
			g.FallProgress = 1
			g.Phase = GodPhaseLanding
			g.PhaseTime = 0
		}

	case GodPhaseDone:
		return GodCinematicDone
	}

	return GodCinematicNone
}

// HandleKey processa teclas durante a cinemática.
func (g *GodCinematicState) HandleKey(ev *tcell.EventKey) GodCinematicAction {
	if ev == nil {
		return GodCinematicNone
	}
	if ev.Key() == tcell.KeyEsc {
		g.Phase = GodPhaseDone
		return GodCinematicDone
	}

	switch g.Phase {
	case GodPhaseReveal:
		if ev.Key() == tcell.KeyEnter || (ev.Key() == tcell.KeyRune && ev.Str() == " ") {
			g.RevealProgress = 1
			g.Phase = GodPhaseDialogue
			g.PhaseTime = 0
			g.DialogueIndex = 0
			g.DialogueChars = 0
		}

	case GodPhaseDialogue, GodPhaseAfterDialogue:
		if ev.Key() == tcell.KeyEnter || (ev.Key() == tcell.KeyRune && ev.Str() == " ") {
			lines := g.currentLines()
			if g.DialogueIndex >= len(lines) {
				return GodCinematicNone
			}
			total := utf8.RuneCountInString(lines[g.DialogueIndex].Text)
			if g.DialogueChars < total {
				g.DialogueChars = total
				return GodCinematicNone
			}
			g.DialogueIndex++
			g.PhaseTime = 0
			g.DialogueChars = 0
			if g.DialogueIndex >= len(lines) {
				if g.Phase == GodPhaseDialogue {
					g.Phase = GodPhaseInput
				} else {
					g.Phase = GodPhaseFall
					g.FallProgress = 0
				}
			}
		}

	case GodPhaseInput:
		switch ev.Key() {
		case tcell.KeyBackspace, tcell.KeyBackspace2:
			if len(g.PlayerInput) > 0 {
				_, size := utf8.DecodeLastRuneInString(g.PlayerInput)
				g.PlayerInput = g.PlayerInput[:len(g.PlayerInput)-size]
			}
		case tcell.KeyEnter:
			g.Phase = GodPhaseAnalyze
			g.PhaseTime = 0
		case tcell.KeyRune:
			if utf8.RuneCountInString(g.PlayerInput) < 40 {
				g.PlayerInput += ev.Str()
			}
		}

	case GodPhaseAnalyze:
		if ev.Key() == tcell.KeyEnter {
			g.Phase = GodPhaseAfterDialogue
			g.PhaseTime = 0
			g.DialogueIndex = 0
			g.DialogueChars = 0
		}

	case GodPhaseFall:
		if ev.Key() == tcell.KeyEnter {
			g.FallProgress = 1
			g.Phase = GodPhaseLanding
			g.PhaseTime = 0
		}

	case GodPhaseLanding:
		if ev.Key() == tcell.KeyEnter || (ev.Key() == tcell.KeyRune && ev.Str() == " ") {
			g.Phase = GodPhaseDone
			return GodCinematicDone
		}
	}

	return GodCinematicNone
}

// RenderGodCinematic renderiza a fase atual da cinemática com Deus.
func RenderGodCinematic(s tcell.Screen, state *GodCinematicState, width, height int) {
	if s == nil || state == nil || width <= 0 || height <= 0 {
		return
	}
	theme := DefaultTheme()

	switch state.Phase {
	case GodPhaseFall:
		renderGodFall(s, state, theme, width, height)
	case GodPhaseLanding:
		renderGodLanding(s, state, theme, width, height)
	default:
		renderGodHeaven(s, state, theme, width, height)
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func renderGodHeaven(s tcell.Screen, state *GodCinematicState, theme Theme, width, height int) {
	reveal := clamp01(state.RevealProgress)
	t := state.Timer.Seconds()

	boxH := 6
	boxY := height - boxH - 1
	if boxY < 1 {
		boxY = 1
	}
	boxW := width - 4
	if boxW > 76 {
		boxW = 76
	}
	boxX := (width - boxW) / 2

	// Céu celestial com raios de luz diagonais e sombreamento (░▒▓)
	rayDim := tcell.StyleDefault.Foreground(color.NewRGBColor(42, 48, 72)).Background(color.Reset)
	rayMid := tcell.StyleDefault.Foreground(color.NewRGBColor(88, 78, 52)).Background(color.Reset)
	rayBright := tcell.StyleDefault.Foreground(color.NewRGBColor(168, 142, 72)).Background(color.Reset)
	skyTop := height - boxH - 2
	if skyTop < 0 {
		skyTop = 0
	}
	shimmer := int(t * 2)
	for y := 0; y < skyTop; y++ {
		for x := 0; x < width; x++ {
			diag := (x + y*2 + shimmer) % 18
			if diag == 0 && reveal > 0.15 {
				s.Put(x, y, "▒", rayBright)
			} else if diag == 1 && reveal > 0.15 {
				s.Put(x, y, "░", rayMid)
			} else if y < 2 && (x+y)%9 == 0 {
				s.Put(x, y, "·", rayDim)
			}
		}
	}

	// Dragão Shenlong + Rayquaza em half-blocks (alta densidade)
	cw, ch := 52, 20
	canvas := NewCanvas(cw, ch)
	drawShenlongRayquaza(canvas, reveal, t)

	originX := (width-cw)/2 + state.ShakeX
	sceneH := ch/2 + 6
	originY := (boxY-sceneH)/2 + state.ShakeY
	if originY < 1 {
		originY = 1
	}
	if originY < 0 {
		originY = 0
	}

	// Onda dourada no canvas indo da cabeça do dragão até a esquerda (porta) na fala final
	lines := state.currentLines()
	isFinalLine := state.Phase == GodPhaseAfterDialogue && state.DialogueIndex == len(lines)-1
	var finalProgress float64
	if isFinalLine {
		finalProgress = clamp01(state.PhaseTime.Seconds() / 0.8)
		goldWave := color.NewRGBColor(255, 220, 70)
		brightGold := color.NewRGBColor(255, 250, 180)
		startX := cw - 13
		endX := 2
		waveX := startX - int(float64(startX-endX)*finalProgress)
		for dy := -3; dy <= 3; dy++ {
			wx := waveX + int(math.Abs(float64(dy))*0.6)
			wy := ch/2 + dy
			if wx >= 0 && wx < cw && wy >= 0 && wy < ch {
				canvas.Set(wx, wy, brightGold)
				if wx+1 < cw {
					canvas.Set(wx+1, wy, goldWave)
				}
				if wx+2 < cw && dy >= -2 && dy <= 2 {
					canvas.Set(wx+2, wy, goldWave)
				}
			}
		}
	}

	// Renderiza o dragão primeiro para que o portão e o jogador fiquem visíveis por cima
	canvas.Render(s, originX, originY)

	// Porta celestial e jogador (aparecem após parte do reveal)
	if reveal > 0.35 && height > 15 {
		doorY := originY + ch/2 + 1
		if doorY+4 >= boxY {
			doorY = boxY - 5
		}
		if doorY < 1 {
			doorY = 1
		}
		doorX := width/2 - 22
		if doorX < 2 {
			doorX = 2
		}
		playerX := doorX + 12
		if playerX > width-6 {
			playerX = width - 6
		}

		// Chão celestial de nuvens sob a porta e o jogador
		floorY := doorY + 4
		if floorY < boxY {
			floorGold := tcell.StyleDefault.Foreground(color.NewRGBColor(245, 210, 95)).Background(color.Reset)
			cloudTop := tcell.StyleDefault.Foreground(color.NewRGBColor(220, 230, 245)).Background(color.Reset)
			cloudBase := tcell.StyleDefault.Foreground(color.NewRGBColor(145, 165, 195)).Background(color.Reset)
			for x := 0; x < width; x++ {
				if x >= doorX-1 && x <= doorX+5 {
					s.Put(x, floorY, "═", floorGold)
				} else if (x+int(t))%3 == 0 {
					s.Put(x, floorY, "▓", cloudTop)
				} else {
					s.Put(x, floorY, "▒", cloudTop)
				}
			}
			for y := floorY + 1; y < boxY; y++ {
				for x := 0; x < width; x++ {
					if (x+y)%4 == 0 {
						s.Put(x, y, "░", cloudBase)
					} else {
						s.Put(x, y, "·", rayDim)
					}
				}
			}
		}

		haloStyle := tcell.StyleDefault.Foreground(color.NewRGBColor(245, 210, 95)).Background(color.Reset)
		DrawText(s, doorX-1, doorY, haloStyle, "░")
		DrawText(s, doorX+5, doorY, haloStyle, "░")
		DrawText(s, doorX, doorY, theme.Title, "╔═══╗")
		DrawText(s, doorX, doorY+1, theme.Title, "║   ║")
		DrawText(s, doorX, doorY+2, theme.Title, "║   ║")
		DrawText(s, doorX, doorY+3, theme.Title, "╚═══╝")

		if isFinalLine {
			goldWave := color.NewRGBColor(255, 220, 70)
			brightGold := color.NewRGBColor(255, 250, 180)
			goldStyle := tcell.StyleDefault.Foreground(goldWave).Background(color.Reset)
			brightStyle := tcell.StyleDefault.Foreground(brightGold).Background(color.Reset)
			pushDist := playerX - (doorX + 1)
			px := playerX - int(finalProgress*float64(pushDist))
			if px < doorX+1 {
				px = doorX + 1
			}

			// Cauda de luz saindo do portão atrás do jogador
			for tx := px + 3; tx <= playerX+2; tx++ {
				if tx >= 0 && tx < width {
					DrawText(s, tx, doorY+1, brightStyle, "═")
					DrawText(s, tx, doorY+2, goldStyle, "~")
				}
			}
			DrawText(s, playerX+2, doorY+1, brightStyle, "*")
			DrawText(s, px, doorY, theme.Danger, "\\o/")
			DrawText(s, px, doorY+1, theme.Base, " | ")
			DrawText(s, px, doorY+2, theme.Farm, "[*]")
			DrawText(s, px, doorY+3, theme.Base, "/ \\")
		} else if reveal < 0.65 {
			DrawText(s, doorX, doorY+2, haloStyle, "║ ░ ║")
		} else if reveal < 0.85 {
			popStyle := tcell.StyleDefault.Foreground(color.NewRGBColor(255, 250, 180)).Background(color.Reset)
			DrawText(s, playerX-1, doorY+1, popStyle, "*")
			DrawText(s, playerX+3, doorY+1, popStyle, "*")
			DrawText(s, playerX, doorY+1, popStyle, "\\|/")
			DrawText(s, playerX, doorY+2, popStyle, "(*)")
			DrawText(s, playerX, doorY+3, popStyle, "/|\\")
			DrawText(s, playerX-1, doorY, popStyle, "POP!")
		} else {
			DrawText(s, playerX, doorY+1, theme.Title, " o ")
			DrawText(s, playerX, doorY+2, theme.Base, "/|\\")
			DrawText(s, playerX, doorY+3, theme.Base, "/ \\")
		}
	}

	DrawBox(s, boxX, boxY, boxW, boxH, theme.Title)

	switch state.Phase {
	case GodPhaseReveal:
		DrawCentered(s, boxY+2, width, theme.Hint, "Uma presença celestial surge diante de você...")
		DrawCentered(s, boxY+4, width, theme.Hint, "[Enter] pular")

	case GodPhaseDialogue, GodPhaseAfterDialogue:
		lines := state.currentLines()
		if state.DialogueIndex < len(lines) {
			line := lines[state.DialogueIndex]
			speakerStyle := theme.Title
			if line.Speaker == "Você" {
				speakerStyle = theme.Accent
			} else if state.Phase == GodPhaseAfterDialogue && state.DialogueIndex == len(lines)-1 {
				speakerStyle = theme.Danger
			}
			DrawText(s, boxX+2, boxY+1, speakerStyle, line.Speaker+":")
			shown := sliceRunes(line.Text, state.DialogueChars)
			drawWrappedText(s, boxX+2, boxY+2, boxW-4, theme.Base, shown)
			if state.DialogueChars >= utf8.RuneCountInString(line.Text) {
				DrawText(s, boxX+boxW-16, boxY+boxH-2, theme.Hint, "[Enter] seguir")
			}
		}

	case GodPhaseInput:
		DrawText(s, boxX+2, boxY+1, theme.Title, "Qual poder especial você escolhe?")
		inputLine := "> " + state.PlayerInput + "_"
		DrawText(s, boxX+2, boxY+3, theme.Accent, inputLine)
		DrawText(s, boxX+boxW-19, boxY+boxH-2, theme.Hint, "[Enter] confirmar")

	case GodPhaseAnalyze:
		power := strings.TrimSpace(state.PlayerInput)
		DrawText(s, boxX+2, boxY+1, theme.Title, "Deus:")
		dots := strings.Repeat(".", 1+int(state.PhaseTime/(500*time.Millisecond))%3)
		if power == "" {
			DrawText(s, boxX+2, boxY+2, theme.Base, fmt.Sprintf("Hmm... pensando em algo pra você%s", dots))
		} else {
			DrawText(s, boxX+2, boxY+2, theme.Base, fmt.Sprintf("Hmm... %s... interessante%s", power, dots))
		}
		DrawText(s, boxX+boxW-16, boxY+boxH-2, theme.Hint, "[Enter] seguir")
	}

	if state.Flash {
		flashStyle := tcell.StyleDefault.Foreground(color.Black).Background(color.White)
		blank := strings.Repeat(" ", width)
		for y := 0; y < height; y++ {
			s.PutStrStyled(0, y, blank, flashStyle)
		}
	}
}

func renderGodFall(s tcell.Screen, state *GodCinematicState, theme Theme, width, height int) {
	fallProgress := clamp01(state.FallProgress)
	goldStyle := tcell.StyleDefault.Foreground(color.NewRGBColor(245, 200, 50)).Background(color.Reset)
	brightGoldStyle := tcell.StyleDefault.Foreground(color.NewRGBColor(255, 245, 175)).Background(color.Reset)
	windStyle := tcell.StyleDefault.Foreground(color.NewRGBColor(180, 210, 235)).Background(color.Reset)
	skyShade := tcell.StyleDefault.Foreground(color.NewRGBColor(95, 120, 160)).Background(color.Reset)

	// Subfase 1 (0.00–0.18): parábola saindo do portão celestial com trilha dourada
	if fallProgress < 0.18 {
		u := fallProgress / 0.18 // 0.0 -> 1.0
		doorX := width/2 - 24 - int(u*4)
		if doorX < 2 {
			doorX = 2
		}
		doorY := height / 3
		DrawText(s, doorX, doorY, theme.Title, "╔═══╗")
		DrawText(s, doorX, doorY+1, theme.Title, "║   ║")
		DrawText(s, doorX, doorY+2, theme.Title, "║   ║")
		DrawText(s, doorX, doorY+3, theme.Title, "╚═══╝")

		// Parábola: avança em x da porta até o centro, sobe em arco e começa a cair
		startX := float64(doorX + 3)
		endX := float64(width / 2)
		parabolaPos := func(p float64) (int, int) {
			x := int(startX + (endX-startX)*p)
			arc := -7.0 * (4.0 * p * (1.0 - p))
			y := doorY + int(arc+float64(height/4)*p*p)
			if y < 2 {
				y = 2
			}
			if y > height-4 {
				y = height - 4
			}
			return x, y
		}

		// Trilha de partículas douradas ao longo do arco já percorrido
		for step := 1; step <= 6; step++ {
			tp := u - float64(step)*0.08
			if tp <= 0 {
				continue
			}
			tx, ty := parabolaPos(tp)
			glyph := "*"
			st := goldStyle
			if step == 1 {
				glyph = "+"
				st = brightGoldStyle
			} else if step >= 4 {
				glyph = "."
			}
			DrawText(s, tx, ty, st, glyph)
		}

		px, py := parabolaPos(u)
		DrawText(s, px-1, py-1, theme.Danger, "\\o/")
		DrawText(s, px-1, py, theme.Base, " | ")
		DrawText(s, px-1, py+1, theme.Farm, "[*]")
		DrawText(s, px-1, py+2, theme.Base, "/ \\")
		DrawText(s, px+3, py-1, theme.Title, "AAAHHHH!")

		DrawCentered(s, height-2, width, theme.Hint, "[Enter] pular queda")
		return
	}

	// Subfase 3 (0.78–1.00): zoom-out mostrando céu acima, chão verde abaixo e um pontinho caindo rápido
	if fallProgress >= 0.78 {
		zoomU := clamp01((fallProgress - 0.78) / 0.22)
		skyLineY := 1
		groundY := height - 4
		if groundY <= skyLineY+2 {
			groundY = height - 1
		}

		// Céu distante em cima
		cloudStyle := tcell.StyleDefault.Foreground(color.White).Background(color.Reset)
		for i := 0; i < 6; i++ {
			cx := (i * 15) % max(1, width-6)
			cy := skyLineY + (i % 2)
			DrawText(s, cx, cy, cloudStyle, "~~~ ~~")
		}

		// Chão verde distante em camadas lá embaixo, com árvores e matos em miniatura
		grassStyle := tcell.StyleDefault.Foreground(color.NewRGBColor(86, 185, 92)).Background(color.Reset)
		earthStyle := tcell.StyleDefault.Foreground(color.NewRGBColor(115, 86, 54)).Background(color.Reset)
		treeLeaf := tcell.StyleDefault.Foreground(color.NewRGBColor(48, 148, 62)).Background(color.Reset)
		treeTrunk := tcell.StyleDefault.Foreground(color.NewRGBColor(120, 82, 46)).Background(color.Reset)
		s.PutStrStyled(0, groundY, strings.Repeat("═", width), grassStyle)
		if groundY+1 < height {
			s.PutStrStyled(0, groundY+1, strings.Repeat("▓", width), theme.Farm)
		}
		if groundY+2 < height {
			s.PutStrStyled(0, groundY+2, strings.Repeat("▒", width), earthStyle)
		}
		if groundY >= 3 {
			centerX := width / 2
			for _, offset := range []int{-28, -19, 17, 26} {
				tx := centerX + offset
				if tx >= 0 && tx+2 < width {
					DrawText(s, tx, groundY-2, treeLeaf, "▓▒▓")
					DrawText(s, tx+1, groundY-1, treeTrunk, "│")
				}
			}
			for _, offset := range []int{-24, -14, -9, 9, 14, 22} {
				gx := centerX + offset
				if gx >= 0 && gx < width {
					DrawText(s, gx, groundY-1, grassStyle, "w")
				}
			}
		}

		// Pontinho branco/vermelho caindo bem rápido em direção ao chão (aceleração quadrática)
		dropY := skyLineY + int((zoomU*zoomU)*float64(groundY-skyLineY))
		if dropY >= groundY {
			dropY = groundY - 1
		}
		px := width / 2
		dotStyle := tcell.StyleDefault.Foreground(color.NewRGBColor(255, 70, 60)).Background(color.Reset)
		if int(state.PhaseTime/(60*time.Millisecond))%2 == 0 {
			dotStyle = tcell.StyleDefault.Foreground(color.White).Background(color.Reset)
		}
		for trail := 1; trail <= 3; trail++ {
			ty := dropY - trail
			if ty > skyLineY {
				DrawText(s, px, ty, windStyle, "│")
			}
		}
		DrawText(s, px, dropY, dotStyle, "O")

		DrawCentered(s, height-2, width, theme.Hint, "[Enter] pular queda")
		return
	}

	// Subfase 2 (0.18–0.78): queda livre vertical com vento, nuvens e créditos rolando
	fallU := clamp01((fallProgress - 0.18) / 0.60)

	// Gradiente suave de céu no topo
	if height > 6 {
		s.PutStrStyled(0, 0, strings.Repeat("░", width), skyShade)
	}

	// Riscos de vento verticais para sensação de velocidade
	windOffset := int(state.PhaseTime / (30 * time.Millisecond))
	windGlyphs := []string{"|", ":", "."}
	for i := 0; i < 18; i++ {
		wx := (i*11 + 3) % max(1, width-1)
		wy := height - 1 - ((windOffset*2 + i*5) % max(1, height))
		DrawText(s, wx, wy, windStyle, windGlyphs[i%len(windGlyphs)])
	}

	// Nuvens passando rápido para cima em duas camadas (paralaxe)
	cloudStyle := tcell.StyleDefault.Foreground(color.White).Background(color.Reset)
	cloudFarStyle := tcell.StyleDefault.Foreground(color.NewRGBColor(170, 185, 205)).Background(color.Reset)
	offset := int(state.PhaseTime / (45 * time.Millisecond))
	for i := 0; i < 6; i++ {
		cx := (i*21 + 5) % max(1, width-6)
		cy := height - ((offset/2 + i*9) % max(1, height))
		DrawText(s, cx, cy, cloudFarStyle, "░░░ ░░")
	}
	for i := 0; i < 8; i++ {
		cx := (i * 19) % max(1, width-6)
		cy := height - ((offset + i*7) % max(1, height))
		DrawText(s, cx, cy, cloudStyle, "~~~ ~~")
	}

	// Créditos rolando durante a queda longa (sem sobrepor o hint inferior)
	creditStart := height - int(fallU*float64(height+len(fallCredits)+6))
	for i, line := range fallCredits {
		cy := creditStart + i
		if cy >= 1 && cy < height-2 {
			st := theme.Hint
			if i == 0 {
				st = theme.Title
			}
			DrawCentered(s, cy, width, st, line)
		}
	}

	// Jogador caindo nu no centro
	px := width / 2
	py := height / 3
	DrawText(s, px-1, py-1, theme.Danger, "\\o/")
	DrawText(s, px-1, py, theme.Base, " | ")
	DrawText(s, px-1, py+1, theme.Farm, "[*]")
	DrawText(s, px-1, py+2, theme.Base, "/ \\")
	DrawText(s, px+4, py-1, theme.Title, "AAAHHHH!")

	DrawCentered(s, height-2, width, theme.Hint, "[Enter] pular queda")
}

func renderGodLanding(s tcell.Screen, state *GodCinematicState, theme Theme, width, height int) {
	const impactDuration = 450 * time.Millisecond
	t := state.PhaseTime
	impacting := t < impactDuration
	progress := 1.0
	if impacting {
		progress = float64(t) / float64(impactDuration)
	}

	// Leve tremor de câmera (1-2 células) logo após o impacto no chão
	shakeX, shakeY := 0, 0
	if impacting && progress >= 0.45 {
		step := int(t / (45 * time.Millisecond))
		if step%2 == 0 {
			shakeX = 1
			shakeY = 1
		} else {
			shakeX = -1
			shakeY = 0
		}
	}

	groundY := height/2 + 2 + shakeY
	if groundY < 4 {
		groundY = 4
	}
	if groundY >= height {
		groundY = height - 1
	}
	grassStyle := tcell.StyleDefault.Foreground(color.NewRGBColor(86, 185, 92)).Background(color.Reset)
	earthStyle := tcell.StyleDefault.Foreground(color.NewRGBColor(115, 86, 54)).Background(color.Reset)
	s.PutStrStyled(0, groundY, strings.Repeat("═", width), grassStyle)
	if groundY+1 < height {
		s.PutStrStyled(0, groundY+1, strings.Repeat("▓", width), theme.Farm)
	}
	if groundY+2 < height {
		s.PutStrStyled(0, groundY+2, strings.Repeat("▒", width), earthStyle)
	}
	px := width/2 + shakeX

	dustStyle := tcell.StyleDefault.Foreground(color.NewRGBColor(210, 195, 160)).Background(color.Reset)
	flowerStyle := tcell.StyleDefault.Foreground(color.NewRGBColor(255, 190, 210)).Background(color.Reset)

	// Nos primeiros 0.45s, jogador desce os últimos metros e bate no chão
	if impacting && progress < 0.45 {
		dropU := progress / 0.45
		py := int(float64(groundY-4) * dropU)
		if py < 1 {
			py = 1
		}
		DrawText(s, px-1, py-3, theme.Danger, "\\o/")
		DrawText(s, px-1, py-2, theme.Base, " | ")
		DrawText(s, px-1, py-1, theme.Farm, "[*]")
		DrawText(s, px-1, py, theme.Base, "/ \\")
		return
	}

	// Pequena cratera e poeira se expandindo no impacto
	spread := 0
	if impacting {
		spread = int(((progress - 0.45) / 0.55) * 4)
	}
	DrawText(s, px-5-spread, groundY, dustStyle, "░~")
	DrawText(s, px+4+spread, groundY, dustStyle, "~░")
	DrawText(s, px-4-spread, groundY-1, dustStyle, "▒")
	DrawText(s, px+4+spread, groundY-1, dustStyle, "▒")
	DrawText(s, px-3, groundY+1, dustStyle, "└─────┘")

	// Árvores na planície (responsivas para continuarem visíveis em telas reduzidas)
	treeLeaf := tcell.StyleDefault.Foreground(color.NewRGBColor(48, 148, 62)).Background(color.Reset)
	treeLeafHi := tcell.StyleDefault.Foreground(color.NewRGBColor(92, 195, 88)).Background(color.Reset)
	treeTrunk := tcell.StyleDefault.Foreground(color.NewRGBColor(120, 82, 46)).Background(color.Reset)
	treeOffsets := []int{-28, -19, 17, 26}
	if width < 62 {
		treeOffsets = []int{-14, 10}
	}
	if width < 38 {
		treeOffsets = []int{-10, 6}
	}
	for _, offset := range treeOffsets {
		tx := px + offset
		if tx < 0 {
			tx = 0
		}
		if tx+4 >= width {
			tx = width - 5
		}
		if tx < 0 || groundY < 5 {
			continue
		}
		DrawText(s, tx+1, groundY-5, treeLeafHi, "▓▓▓")
		DrawText(s, tx, groundY-4, treeLeaf, "▓▓▓▓▓")
		DrawText(s, tx, groundY-3, treeLeaf, "▒▒▓▒▒")
		DrawText(s, tx+2, groundY-2, treeTrunk, "│")
		DrawText(s, tx+2, groundY-1, treeTrunk, "│")
	}

	// Matos, tufos de grama e flores espalhados pela planície
	for _, offset := range []int{-33, -24, -14, -10, -7, 7, 11, 14, 22, 31} {
		gx := px + offset
		if gx >= 0 && gx < width {
			DrawText(s, gx, groundY-1, grassStyle, "w")
		}
	}
	for _, offset := range []int{-22, -16, -8, 8, 15, 23} {
		bx := px + offset
		if bx >= 0 && bx+2 < width {
			DrawText(s, bx, groundY-1, theme.Farm, "░▒░")
		}
	}
	for _, offset := range []int{-12, 9, 20, -25} {
		fx := px + offset
		if fx >= 0 && fx < width {
			DrawText(s, fx, groundY-1, flowerStyle, "*")
		}
	}

	// Jogador inteiro com a folha [*] em destaque
	DrawText(s, px-1, groundY-4, theme.Base, " o ")
	DrawText(s, px-1, groundY-3, theme.Base, "/|\\")
	DrawText(s, px-1, groundY-2, theme.Farm, "[*]")
	DrawText(s, px-1, groundY-1, theme.Base, "/ \\")

	if !impacting {
		msgY := groundY + 3
		hintY := groundY + 5
		if hintY >= height {
			hintY = height - 1
			msgY = hintY - 2
		}
		if msgY < 0 {
			msgY = 0
		}
		DrawCentered(s, msgY, width, theme.Accent, state.text("landing", "Ploft! Você caiu inteiro... e pelado. Sorte que tinha uma folha por perto."))
		DrawCentered(s, hintY, width, theme.Hint, "[Enter] continuar")
	}
}

func drawShenlongRayquaza(c *Canvas, progress, t float64) {
	progress = clamp01(progress)
	emerald := color.NewRGBColor(32, 200, 96)
	darkGreen := color.NewRGBColor(14, 96, 44)
	gold := color.NewRGBColor(245, 200, 48)
	brightGold := color.NewRGBColor(255, 245, 175)
	brightRed := color.NewRGBColor(255, 52, 46)
	cloudCol := color.NewRGBColor(180, 195, 210)
	starWhite := color.NewRGBColor(245, 245, 255)

	// Nuvens sutis no céu
	for i := 0; i < 4; i++ {
		cx := (i*14 + 2) % max(1, c.Width-8)
		cy := 2 + (i%2)*(c.Height-5)
		for dx := 0; dx < 7; dx++ {
			if cx+dx < c.Width && cy >= 0 && cy < c.Height {
				c.Set(cx+dx, cy, cloudCol)
			}
		}
	}

	// Aura celestial suave (pontos dourados/brancos piscando ao redor do dragão)
	phase := int(t * 5)
	auraPts := [][2]int{
		{6, 3}, {12, 16}, {18, 2}, {25, 17}, {32, 3},
		{38, 16}, {44, 2}, {49, 14}, {15, 6}, {36, 12},
	}
	for i, pt := range auraPts {
		if (phase+i)%3 == 0 {
			continue
		}
		if pt[0] >= 0 && pt[0] < c.Width && pt[1] >= 0 && pt[1] < c.Height {
			col := brightGold
			if i%2 == 0 {
				col = starWhite
			}
			c.Set(pt[0], pt[1], col)
		}
	}

	// Corpo em "S" mais expressivo com espinhos/barbatana dourada nas costas
	maxX := int(float64(c.Width) * progress)
	midY := float64(c.Height) / 2.0
	for x := 3; x < c.Width-6 && x <= maxX; x++ {
		wave := int(midY + 4.8*math.Sin(float64(x)*0.24-t*3.2))
		for dy := -2; dy <= 2; dy++ {
			y := wave + dy
			if y < 0 || y >= c.Height {
				continue
			}
			col := emerald
			if dy == 2 || dy == -2 {
				col = darkGreen
			}
			// Anéis e listras douradas estilo Rayquaza
			if (x%8 == 0 || x%8 == 1) && dy >= -1 && dy <= 1 {
				col = gold
			}
			c.Set(x, y, col)
		}
		// Barbatana / espinhos dourados ao longo das costas
		if x%4 == 0 && wave-3 >= 0 && wave-3 < c.Height {
			c.Set(x, wave-3, gold)
		}
	}

	// Cabeça com focinho definido, crista/chifres maiores, olhos vermelhos brilhantes e bigodes longos
	if progress >= 0.72 {
		hx := c.Width - 13
		hy := int(midY + 2.8*math.Sin(float64(hx)*0.24-t*3.2))
		if hy < 4 {
			hy = 4
		}
		if hy > c.Height-5 {
			hy = c.Height - 5
		}
		// Crânio principal
		for y := hy - 2; y <= hy+2; y++ {
			for x := hx; x <= hx+6; x++ {
				if x >= 0 && x < c.Width && y >= 0 && y < c.Height {
					col := emerald
					if y == hy-2 || y == hy+2 || x == hx+6 {
						col = darkGreen
					}
					c.Set(x, y, col)
				}
			}
		}
		// Focinho alongado
		for x := hx + 7; x <= hx+9; x++ {
			for y := hy - 1; y <= hy+1; y++ {
				if x >= 0 && x < c.Width && y >= 0 && y < c.Height {
					col := emerald
					if y == hy+1 {
						col = darkGreen
					}
					c.Set(x, y, col)
				}
			}
		}
		// Crista / chifres dourados maiores
		for _, pt := range [][2]int{
			{hx, hy - 3}, {hx + 1, hy - 3}, {hx + 2, hy - 4},
			{hx + 4, hy - 3}, {hx + 5, hy - 4}, {hx + 6, hy - 4},
		} {
			if pt[0] >= 0 && pt[0] < c.Width && pt[1] >= 0 && pt[1] < c.Height {
				c.Set(pt[0], pt[1], brightGold)
			}
		}
		// Olhos vermelhos brilhantes com destaque
		for _, pt := range [][2]int{{hx + 2, hy - 1}, {hx + 3, hy - 1}, {hx + 4, hy - 1}} {
			if pt[0] >= 0 && pt[0] < c.Width && pt[1] >= 0 && pt[1] < c.Height {
				c.Set(pt[0], pt[1], brightRed)
			}
		}
		if hx+3 >= 0 && hx+3 < c.Width && hy-1 >= 0 && hy-1 < c.Height {
			c.Set(hx+3, hy-1, starWhite)
		}
		// Bigodes longos ondulando
		sway := int(math.Round(math.Sin(t * 4.5)))
		for i := 1; i <= 5; i++ {
			wx := hx + 7 + i
			wy := hy + 1 + i/2 + (sway * i / 4)
			if wx >= 0 && wx < c.Width && wy >= 0 && wy < c.Height {
				c.Set(wx, wy, gold)
			}
		}
	}
}

func sliceRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	count := 0
	for i := range s {
		if count == n {
			return s[:i]
		}
		count++
	}
	return s
}

func drawWrappedText(s tcell.Screen, x, y, maxW int, style tcell.Style, text string) {
	if maxW <= 0 {
		return
	}
	words := strings.Fields(text)
	line := ""
	row := y
	for _, w := range words {
		candidate := w
		if line != "" {
			candidate = line + " " + w
		}
		if utf8.RuneCountInString(candidate) > maxW {
			DrawText(s, x, row, style, line)
			row++
			line = w
		} else {
			line = candidate
		}
	}
	if line != "" {
		DrawText(s, x, row, style, line)
	}
}
