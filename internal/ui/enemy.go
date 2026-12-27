package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

// EnemyTier defines the classification and size constraints of an enemy.
type EnemyTier int

const (
	EnemyNormal EnemyTier = iota
	EnemyElite
	EnemyBoss
)

// MoveBehavior defines how an enemy updates its position each tick.
type MoveBehavior func(e *Enemy, targetX, targetY float64, dt time.Duration)

// AttackBehavior defines how an enemy attempts to damage a target.
type AttackBehavior func(e *Enemy, targetX, targetY float64) (damage int, hit bool)

// Enemy represents a generic enemy entity in the world.
type Enemy struct {
	Name   string
	Tier   EnemyTier
	X      float64
	Y      float64
	Width  int
	Height int
	HP     int
	MaxHP  int
	Damage int
	Sprite []string
	Move   MoveBehavior
	Attack AttackBehavior
}

// NewEnemy creates a new Enemy and validates its dimensions against its tier bounds.
func NewEnemy(name string, tier EnemyTier, x, y float64, width, height, maxHP, damage int, sprite []string, move MoveBehavior, attack AttackBehavior) (*Enemy, error) {
	e := &Enemy{
		Name:   name,
		Tier:   tier,
		X:      x,
		Y:      y,
		Width:  width,
		Height: height,
		HP:     maxHP,
		MaxHP:  maxHP,
		Damage: damage,
		Sprite: sprite,
		Move:   move,
		Attack: attack,
	}
	if err := e.Validate(); err != nil {
		return nil, err
	}
	e.Clamp()
	return e, nil
}

// Validate checks that the enemy's size obeys the bounds of its tier.
func (e *Enemy) Validate() error {
	if e.Width < 1 || e.Height < 1 {
		return fmt.Errorf("enemy %q: size must be at least 1x1, got %dx%d", e.Name, e.Width, e.Height)
	}
	switch e.Tier {
	case EnemyNormal:
		if e.Width > 2 || e.Height > 2 {
			return fmt.Errorf("normal enemy %q: max size is 2x2, got %dx%d", e.Name, e.Width, e.Height)
		}
	case EnemyElite:
		if e.Width > 4 || e.Height > 4 {
			return fmt.Errorf("elite enemy %q: max size is 4x4, got %dx%d", e.Name, e.Width, e.Height)
		}
	case EnemyBoss:
		// No upper size limit for bosses.
	default:
		return fmt.Errorf("enemy %q: unknown tier %d", e.Name, e.Tier)
	}
	return nil
}

// Clamp keeps the enemy within the world bounds.
func (e *Enemy) Clamp() {
	maxX := float64(WorldWidth - e.Width)
	maxY := float64(WorldHeight - e.Height)
	if maxX < 0 {
		maxX = 0
	}
	if maxY < 0 {
		maxY = 0
	}
	if e.X < 0 {
		e.X = 0
	} else if e.X > maxX {
		e.X = maxX
	}
	if e.Y < 0 {
		e.Y = 0
	} else if e.Y > maxY {
		e.Y = maxY
	}
}

// OverlapsPlayer reports whether the enemy's AABB overlaps the given player rectangle.
func (e *Enemy) OverlapsPlayer(px, py, pw, ph float64) bool {
	return e.X < px+pw &&
		e.X+float64(e.Width) > px &&
		e.Y < py+ph &&
		e.Y+float64(e.Height) > py
}

// OverlapsEnemy reports whether this enemy's AABB overlaps another enemy's AABB.
func (e *Enemy) OverlapsEnemy(other *Enemy) bool {
	if other == nil || e == other {
		return false
	}
	return e.X < other.X+float64(other.Width) &&
		e.X+float64(e.Width) > other.X &&
		e.Y < other.Y+float64(other.Height) &&
		e.Y+float64(e.Height) > other.Y
}

// IdleMove returns a MoveBehavior that keeps the enemy stationary.
func IdleMove() MoveBehavior {
	return func(e *Enemy, targetX, targetY float64, dt time.Duration) {}
}

// PatrolMove returns a MoveBehavior that patrols horizontally between minX and maxX.
func PatrolMove(minX, maxX, speed float64) MoveBehavior {
	dir := 1.0
	return func(e *Enemy, targetX, targetY float64, dt time.Duration) {
		e.X += dir * speed * dt.Seconds()
		if e.X <= minX {
			e.X = minX
			dir = 1.0
		} else if e.X >= maxX {
			e.X = maxX
			dir = -1.0
		}
		e.Clamp()
	}
}

// ChaseMove returns a MoveBehavior that moves toward the target when within aggroRange.
func ChaseMove(speed, aggroRange float64) MoveBehavior {
	return func(e *Enemy, targetX, targetY float64, dt time.Duration) {
		dx := targetX - (e.X + float64(e.Width)/2)
		dy := targetY - (e.Y + float64(e.Height)/2)
		dist := math.Hypot(dx, dy)
		if dist == 0 || dist > aggroRange {
			return
		}
		step := speed * dt.Seconds()
		if step > dist {
			step = dist
		}
		e.X += (dx / dist) * step
		e.Y += (dy / dist) * step
		e.Clamp()
	}
}

// MeleeAttack returns an AttackBehavior that hits when the target's 1x1 AABB
// is within attackRange of the enemy's full AABB.
func MeleeAttack(attackRange float64) AttackBehavior {
	return func(e *Enemy, targetX, targetY float64) (int, bool) {
		dx := 0.0
		if targetX+1 < e.X {
			dx = e.X - (targetX + 1)
		} else if targetX > e.X+float64(e.Width) {
			dx = targetX - (e.X + float64(e.Width))
		}
		dy := 0.0
		if targetY+1 < e.Y {
			dy = e.Y - (targetY + 1)
		} else if targetY > e.Y+float64(e.Height) {
			dy = targetY - (e.Y + float64(e.Height))
		}
		if math.Hypot(dx, dy) <= attackRange {
			return e.Damage, true
		}
		return 0, false
	}
}

// RenderEnemy draws the enemy sprite inside the viewport and its HP bar/value directly above it.
func RenderEnemy(s tcell.Screen, e *Enemy, camX, camY, arenaW, height int) {
	if s == nil || e == nil || e.HP <= 0 {
		return
	}

	sx := 1 + int(math.Round(e.X)) - camX
	sy := 1 + int(math.Round(e.Y)) - camY

	hpColor := color.NewHexColor(0xef4444)
	if e.Tier == EnemyElite {
		hpColor = color.NewHexColor(0xf59e0b)
	} else if e.Tier == EnemyBoss {
		hpColor = color.NewHexColor(0xa855f7)
	}
	spriteStyle := tcell.StyleDefault.Foreground(hpColor).Background(color.Reset)
	hpStyle := tcell.StyleDefault.Foreground(color.NewHexColor(0xf87171)).Background(color.Reset)

	// Draw HP bar/value directly above the enemy sprite.
	hpY := sy - 1
	if hpY >= 1 && hpY < height-1 {
		barW := e.Width
		if barW < 3 {
			barW = 3
		}
		ratio := 0.0
		if e.MaxHP > 0 {
			ratio = float64(e.HP) / float64(e.MaxHP)
		}
		if ratio < 0 {
			ratio = 0
		} else if ratio > 1 {
			ratio = 1
		}
		filled := int(math.Round(ratio * float64(barW)))
		bar := "[" + strings.Repeat("#", filled) + strings.Repeat("-", barW-filled) + fmt.Sprintf("]%d/%d", e.HP, e.MaxHP)
		startX := sx
		for i, r := range bar {
			px := startX + i
			if px >= 1 && px < arenaW-1 {
				s.SetContent(px, hpY, r, nil, hpStyle)
			}
		}
	}

	// Draw sprite rows within the viewport.
	for row := 0; row < e.Height && row < len(e.Sprite); row++ {
		py := sy + row
		if py < 1 || py >= height-1 {
			continue
		}
		col := 0
		for _, r := range e.Sprite[row] {
			if col >= e.Width {
				break
			}
			px := sx + col
			if px >= 1 && px < arenaW-1 && r != ' ' {
				s.SetContent(px, py, r, nil, spriteStyle)
			}
			col++
		}
	}
}
