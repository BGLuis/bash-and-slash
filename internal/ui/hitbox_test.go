package ui

import (
	"testing"

	"github.com/gdamore/tcell/v3"
)

type pos struct{ x, y int }

type stubScreen struct {
	tcell.Screen
	cells map[pos]rune
}

func (s *stubScreen) SetContent(x, y int, primary rune, combining []rune, style tcell.Style) {
	s.cells[pos{x, y}] = primary
}

func TestMeleeAttackUsesFullAABB(t *testing.T) {
	elite, err := NewEnemy("Rei Slime", EnemyElite, 100, 100, 4, 2, 60, 10, []string{"/oo\\", "\\__/"}, nil, MeleeAttack(1.0))
	if err != nil {
		t.Fatalf("NewEnemy failed: %v", err)
	}

	// Player touching the bottom-right corner of the 4x2 enemy must be hit.
	if dmg, hit := elite.Attack(elite, 104, 102); !hit || dmg != 10 {
		t.Fatalf("expected hit at touching corner (104,102), got hit=%v dmg=%d", hit, dmg)
	}

	// Player touching the left edge of the enemy must be hit.
	if dmg, hit := elite.Attack(elite, 99, 100); !hit || dmg != 10 {
		t.Fatalf("expected hit at left edge (99,100), got hit=%v dmg=%d", hit, dmg)
	}

	// Player well outside attackRange must miss.
	if dmg, hit := elite.Attack(elite, 106, 102); hit || dmg != 0 {
		t.Fatalf("expected miss at (106,102), got hit=%v dmg=%d", hit, dmg)
	}
}

func TestRenderEnemyAlignsWithArenaInnerCoords(t *testing.T) {
	s := &stubScreen{cells: map[pos]rune{}}

	e, err := NewEnemy("Slime", EnemyNormal, 10, 10, 2, 1, 20, 4, []string{"oo"}, nil, nil)
	if err != nil {
		t.Fatalf("NewEnemy failed: %v", err)
	}

	camX, camY := 5, 5
	RenderEnemy(s, e, camX, camY, 30, 20)

	// World (10,10) with cam (5,5) must render at screen (1+5, 1+5) = (6,6).
	if r := s.cells[pos{6, 6}]; r != 'o' {
		t.Fatalf("expected enemy sprite at (6,6), got %q", r)
	}
	if r := s.cells[pos{7, 6}]; r != 'o' {
		t.Fatalf("expected enemy sprite at (7,6), got %q", r)
	}
}
