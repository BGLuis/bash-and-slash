package ui

import (
	"testing"

	"github.com/gdamore/tcell/v3"
)

func TestNewMenuStateWithoutSave(t *testing.T) {
	state := NewMenuState(false)
	if len(state.Items) != 3 {
		t.Fatalf("esperava 3 itens sem save, obteve %d", len(state.Items))
	}
	for _, item := range state.Items {
		if item.Label == "Continuar" || item.Action == MenuContinue {
			t.Fatalf("não deveria conter opção Continuar sem save: %+v", state.Items)
		}
	}
	if state.Items[0].Action != MenuStart || state.Items[1].Action != MenuOptions || state.Items[2].Action != MenuQuit {
		t.Fatalf("ordem inesperada sem save: %+v", state.Items)
	}
}

func TestNewMenuStateWithSave(t *testing.T) {
	state := NewMenuState(true)
	if len(state.Items) != 4 {
		t.Fatalf("esperava 4 itens com save, obteve %d", len(state.Items))
	}
	if state.Items[1].Label != "Continuar" || state.Items[1].Action != MenuContinue {
		t.Fatalf("esperava Continuar na posição 1, obteve %+v", state.Items[1])
	}
}

func TestMenuNavigationWrapAround(t *testing.T) {
	state := NewMenuState(false)

	state.MoveUp()
	if state.Selected != 2 {
		t.Fatalf("MoveUp a partir de 0 deveria ir para 2, obteve %d", state.Selected)
	}
	if got := state.CurrentAction(); got != MenuQuit {
		t.Fatalf("esperava MenuQuit, obteve %v", got)
	}

	state.MoveDown()
	if state.Selected != 0 {
		t.Fatalf("MoveDown a partir de 2 deveria ir para 0, obteve %d", state.Selected)
	}
	if got := state.CurrentAction(); got != MenuStart {
		t.Fatalf("esperava MenuStart, obteve %v", got)
	}
}

func TestMenuHandleKey(t *testing.T) {
	state := NewMenuState(true)

	if got := state.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone)); got != MenuNone {
		t.Fatalf("esperava MenuNone ao navegar para baixo, obteve %v", got)
	}
	if state.CurrentAction() != MenuContinue {
		t.Fatalf("esperava MenuContinue após KeyDown, obteve %v", state.CurrentAction())
	}

	if got := state.HandleKey(tcell.NewEventKey(tcell.KeyRune, "s", tcell.ModNone)); got != MenuNone {
		t.Fatalf("esperava MenuNone ao pressionar 's', obteve %v", got)
	}
	if state.CurrentAction() != MenuOptions {
		t.Fatalf("esperava MenuOptions após 's', obteve %v", state.CurrentAction())
	}

	if got := state.HandleKey(tcell.NewEventKey(tcell.KeyRune, "W", tcell.ModNone)); got != MenuNone {
		t.Fatalf("esperava MenuNone ao pressionar 'W', obteve %v", got)
	}
	if state.CurrentAction() != MenuContinue {
		t.Fatalf("esperava MenuContinue após 'W', obteve %v", state.CurrentAction())
	}

	if got := state.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone)); got != MenuContinue {
		t.Fatalf("esperava MenuContinue ao pressionar Enter, obteve %v", got)
	}

	if got := state.HandleKey(tcell.NewEventKey(tcell.KeyRune, " ", tcell.ModNone)); got != MenuContinue {
		t.Fatalf("esperava MenuContinue ao pressionar Espaço, obteve %v", got)
	}

	if got := state.HandleKey(tcell.NewEventKey(tcell.KeyRune, "q", tcell.ModNone)); got != MenuQuit {
		t.Fatalf("esperava MenuQuit ao pressionar 'q', obteve %v", got)
	}

	if got := state.HandleKey(tcell.NewEventKey(tcell.KeyEsc, "", tcell.ModNone)); got != MenuQuit {
		t.Fatalf("esperava MenuQuit ao pressionar Esc, obteve %v", got)
	}
}
