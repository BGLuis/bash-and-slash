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
	FacingX      float64
	FacingY      float64
	Weapon       Weapon
	Enemies      []*Enemy
	SessionKills        int
	TotalKills          int
	SessionKillsByEnemy map[string]int
	TotalKillsByEnemy   map[string]int
	Inventory           map[string]int
	Wave                int
	MaxWaves            int
	attackCooldown      time.Duration
	slashTimer       time.Duration
	enemyHitCooldown time.Duration
	spawnTimer       time.Duration
	regenTimer       time.Duration
	deathCommitted   bool
	Objects          []worldObj
}

// Attack executa um golpe com a arma equipada nos inimigos dentro do alcance.
func (g *GameState) Attack() {
	if g.attackCooldown > 0 || g.HP <= 0 {
		return
	}
	cd := g.Weapon.Cooldown
	if cd <= 0 {
		cd = 350 * time.Millisecond
	}
	g.attackCooldown = cd
	g.slashTimer = 200 * time.Millisecond

	reach := int(math.Round(g.Weapon.Range))
	if reach < 1 {
		reach = 4
	}
	fx, fy := g.FacingX, g.FacingY
	if fx == 0 && fy == 0 {
		fx = 1
	}

	for _, e := range g.Enemies {
		if e == nil || e.HP <= 0 {
			continue
		}
		hit := false
		for step := 1; step <= reach; step++ {
			sx := g.PlayerX + fx*float64(step)
			sy := g.PlayerY + fy*float64(step)
			if sx >= e.X-0.6 && sx <= e.X+float64(e.Width)+0.6 &&
				sy >= e.Y-0.6 && sy <= e.Y+float64(e.Height)+0.6 {
				hit = true
				break
			}
		}
		if hit {
			e.HP -= g.Weapon.Damage
			if e.HP <= 0 {
				e.HP = 0
				g.RecordEnemyKill(e.Name)
				if e.Tier == EnemyElite {
					g.Gold += 20
					if g.Inventory == nil {
						g.Inventory = map[string]int{}
					}
					g.Inventory["Núcleo de Slime"]++
				} else if e.Tier == EnemyBoss {
					g.Gold += 100
				} else {
					g.Gold += 5
				}
			}
		}
	}
}

// Restart reinicia a partida mantendo o total global de abates.
func (g *GameState) Restart() {
	fresh := NewGamePlayState(g.Name, g.ProfessionID, g.Level, g.Gold, g.PowerInput)
	fresh.TotalKills = g.TotalKills
	fresh.TotalKillsByEnemy = g.TotalKillsByEnemy
	*g = *fresh
}

// RecordEnemyKill incrementa o contador total e por tipo de inimigo na sessão atual.
func (g *GameState) RecordEnemyKill(enemyName string) {
	g.SessionKills++
	if g.SessionKillsByEnemy == nil {
		g.SessionKillsByEnemy = map[string]int{}
	}
	g.SessionKillsByEnemy[enemyName]++
}

// RecordKill incrementa o contador temporário da partida/nível atual.
func (g *GameState) RecordKill() {
	g.RecordEnemyKill("unknown")
}

// CommitKills soma os abates da sessão ao total global e zera os contadores temporários.
// Deve ser chamado apenas ao finalizar o nível ou ao morrer, antes de salvar.
func (g *GameState) CommitKills() int {
	g.TotalKills += g.SessionKills
	if g.TotalKillsByEnemy == nil {
		g.TotalKillsByEnemy = map[string]int{}
	}
	for name, count := range g.SessionKillsByEnemy {
		g.TotalKillsByEnemy[name] += count
	}
	g.SessionKills = 0
	g.SessionKillsByEnemy = map[string]int{}
	return g.TotalKills
}

// spawnWave gera os inimigos de uma onda em círculo ao redor do jogador (para cercá-lo).
func (g *GameState) spawnWave(wave int) {
	count := 2 + wave*2
	radius := 11.0 + float64(wave)
	g.Enemies = g.Enemies[:0]
	for i := 0; i < count; i++ {
		angle := (2 * math.Pi * float64(i)) / float64(count)
		sx := g.PlayerX + math.Cos(angle)*radius
		sy := g.PlayerY + math.Sin(angle)*radius
		isElite := (wave >= 2 && i%max(2, 6-wave) == 0)
		var e *Enemy
		if isElite {
			hp := 50 + wave*15
			dmg := 8 + wave*2
			e, _ = NewEnemy("Rei Slime", EnemyElite, sx, sy, 4, 2, hp, dmg, []string{"/oo\\", "\\__/"}, ChaseMove(2.2+float64(wave)*0.2, 40.0), MeleeAttack(2.0))
		} else {
			hp := 18 + wave*6
			dmg := 4 + wave
			e, _ = NewEnemy("Slime", EnemyNormal, sx, sy, 2, 1, hp, dmg, []string{"oo"}, ChaseMove(2.8+float64(wave)*0.2, 40.0), MeleeAttack(1.5))
		}
		if e != nil {
			g.Enemies = append(g.Enemies, e)
		}
	}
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
	cx := float64(WorldWidth / 2)
	cy := float64(WorldHeight / 2)
	slime1, _ := NewEnemy("Slime", EnemyNormal, cx+6, cy, 2, 1, 20, 4, []string{"oo"}, ChaseMove(3.0, 12.0), MeleeAttack(1.5))
	slime2, _ := NewEnemy("Slime", EnemyNormal, cx-10, cy+4, 2, 1, 20, 4, []string{"oo"}, PatrolMove(cx-14, cx-6, 2.5), MeleeAttack(1.5))
	elite, _ := NewEnemy("Rei Slime", EnemyElite, cx+16, cy-6, 4, 2, 60, 10, []string{"/oo\\", "\\__/"}, PatrolMove(cx+12, cx+20, 2.0), MeleeAttack(2.0))
	return &GameState{
		Name:         name,
		ProfessionID: professionID,
		Level:        level,
		HP:           100,
		MaxHP:        100,
		Gold:         gold,
		PowerInput:   powerInput,
		PlayerX:      cx,
		PlayerY:      cy,
		CamX:         cx,
		CamY:         cy,
		FacingX:             1,
		FacingY:             0,
		Weapon:              NewStickWeapon(),
		SessionKillsByEnemy: map[string]int{},
		TotalKillsByEnemy:   map[string]int{},
		Inventory:           map[string]int{},
		Wave:                1,
		MaxWaves:            5,
		Enemies:             []*Enemy{slime1, slime2, elite},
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
	case tcell.KeyEnter:
		if g.HP <= 0 {
			g.Restart()
			return GameNone
		}
		g.Attack()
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
		case " ", "j", "J":
			g.Attack()
		case "r", "R":
			if g.HP <= 0 {
				g.Restart()
			}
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
	decayTimer(&g.attackCooldown)
	decayTimer(&g.slashTimer)
	decayTimer(&g.enemyHitCooldown)
	decayTimer(&g.spawnTimer)

	// Ao morrer, consolida os abates da sessão uma única vez
	if g.HP <= 0 {
		if !g.deathCommitted {
			g.CommitKills()
			g.deathCommitted = true
		}
		return
	}

	// Regeneração passiva de vida (+1 HP a cada 2 segundos enquanto vivo)
	if g.HP < g.MaxHP {
		g.regenTimer += dt
		if g.regenTimer >= 2*time.Second {
			g.regenTimer -= 2 * time.Second
			g.HP += 4
			if g.HP > g.MaxHP {
				g.HP = g.MaxHP
			}
		}
	} else {
		g.regenTimer = 0
	}

	// Sistema de ondas (1 a 5): ao derrotar todos da onda atual, próxima onda cerca o jogador
	if g.HP > 0 {
		alive := 0
		for _, e := range g.Enemies {
			if e != nil && e.HP > 0 {
				alive++
			}
		}
		if alive == 0 {
			if g.Wave < g.MaxWaves {
				g.Wave++
				g.spawnWave(g.Wave)
			} else if g.SessionKills > 0 {
				g.CommitKills()
			}
		}
	}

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
	if mag > 0.05 {
		g.FacingX = dx / math.Hypot(dx, dy)
		g.FacingY = dy / math.Hypot(dx, dy)
	}

	const speed = 14.0
	targetVX := dx * speed * 1.4
	targetVY := dy * speed
	accel := 1.0 - math.Exp(-18.0*sec)
	g.VelX += (targetVX - g.VelX) * accel
	g.VelY += (targetVY - g.VelY) * accel

	// Move o jogador resolvendo colisão AABB em cada eixo contra todo o corpo dos inimigos
	prevX, prevY := g.PlayerX, g.PlayerY
	g.PlayerX += g.VelX * sec
	for _, e := range g.Enemies {
		if e != nil && e.HP > 0 && e.OverlapsPlayer(g.PlayerX, g.PlayerY, 1, 1) {
			g.PlayerX = prevX
			g.VelX = 0
			break
		}
	}
	g.PlayerY += g.VelY * sec
	for _, e := range g.Enemies {
		if e != nil && e.HP > 0 && e.OverlapsPlayer(g.PlayerX, g.PlayerY, 1, 1) {
			g.PlayerY = prevY
			g.VelY = 0
			break
		}
	}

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

	// Atualiza inimigos (comportamentos genéricos de movimento, colisão e ataque)
	for i, e := range g.Enemies {
		if e == nil || e.HP <= 0 {
			continue
		}
		prevEX, prevEY := e.X, e.Y
		if e.Move != nil {
			e.Move(e, g.PlayerX, g.PlayerY, dt)
		}
		e.Clamp()
		blocked := e.OverlapsPlayer(g.PlayerX, g.PlayerY, 1, 1)
		if !blocked {
			for j, other := range g.Enemies {
				if i == j || other == nil || other.HP <= 0 {
					continue
				}
				if e.OverlapsEnemy(other) {
					blocked = true
					break
				}
			}
		}
		if blocked {
			e.X, e.Y = prevEX, prevEY
		}
		if g.enemyHitCooldown <= 0 && g.HP > 0 {
			dmg := 0
			if e.Attack != nil {
				if d, ok := e.Attack(e, g.PlayerX, g.PlayerY); ok {
					dmg = d
				}
			} else if e.OverlapsPlayer(g.PlayerX, g.PlayerY, 1, 1) {
				dmg = e.Damage
			}
			if dmg > 0 {
				g.HP -= dmg
				if g.HP < 0 {
					g.HP = 0
				}
				g.enemyHitCooldown = 600 * time.Millisecond
			}
		}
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

	// Inimigos do mapa com barra de vida acima deles
	for _, e := range state.Enemies {
		RenderEnemy(s, e, camX, camY, arenaW, height)
	}

	// Jogador sempre desenhado no centro da área visível
	centerX := 1 + innerW/2
	centerY := 1 + innerH/2
	if centerX >= 1 && centerX < arenaW-1 && centerY >= 1 && centerY < height-1 {
		playerStyle := theme.Accent
		if state.HP <= 0 {
			playerStyle = theme.Danger
		}
		DrawText(s, centerX, centerY, playerStyle, "@")
		if state.slashTimer > 0 && state.Weapon.Glyph != 0 {
			glyph := string(state.Weapon.Glyph)
			fx, fy := state.FacingX, state.FacingY
			if fx == 0 && fy == 0 {
				fx = 1
			}
			reach := int(math.Round(state.Weapon.Range))
			if reach < 1 {
				reach = 4
			}
			for step := 1; step <= reach; step++ {
				sx := centerX + int(math.Round(fx*float64(step)))
				sy := centerY + int(math.Round(fy*float64(step)))
				if sx >= 1 && sx < arenaW-1 && sy >= 1 && sy < height-1 {
					DrawText(s, sx, sy, theme.Title, glyph)
				}
			}
		}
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
		if state.Weapon.Glyph != 0 {
			DrawText(s, spriteX+11, spriteY+7, theme.Title, string(state.Weapon.Glyph))
		}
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
	line("Onda", fmt.Sprintf("%d/%d", state.Wave, state.MaxWaves), theme.Title)
	line("Ouro", fmt.Sprintf("%d", state.Gold), theme.Title)
	line("Abates", fmt.Sprintf("%d (%d)", state.SessionKills, state.TotalKills), theme.Danger)
	if qty := state.Inventory["Núcleo de Slime"]; qty > 0 {
		line("Núcleo", fmt.Sprintf("%d", qty), theme.Farm)
	}
	if state.Weapon.Name != "" {
		line("Arma", state.Weapon.Name, theme.Accent)
	}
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

	// Tela de Game Over sobre a arena quando o jogador perde toda a vida
	if state.HP <= 0 {
		boxW := 34
		if boxW > arenaW-4 {
			boxW = arenaW - 4
		}
		boxH := 8
		if boxW >= 18 && boxH < height-2 {
			bx := (arenaW - boxW) / 2
			by := (height - boxH) / 2
			DrawBox(s, bx, by, boxW, boxH, theme.Danger)
			DrawCentered(s, by+2, arenaW, theme.Danger, "GAME OVER")
			DrawCentered(s, by+4, arenaW, theme.Base, fmt.Sprintf("Onda alcançada: %d/%d", state.Wave, state.MaxWaves))
			DrawCentered(s, by+6, arenaW, theme.Hint, "[R/Enter] Reiniciar  [ESC] Menu")
		}
	}
}
