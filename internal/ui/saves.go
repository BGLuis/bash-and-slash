package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/BGLuis/bash-and-slash/internal/storage"
	"github.com/gdamore/tcell/v3"
)

// SavesAction representa o resultado de uma tecla na tela de seleção de saves.
type SavesAction int

const (
	SavesNone SavesAction = iota
	SavesLoad
	SavesBack
	SavesDelete
	SavesDuplicate
	SavesRename
)

// SavesState controla a lista de saves exibida em "Continuar".
type SavesState struct {
	Saves       []storage.Save
	Selected    int
	Renaming    bool
	RenameInput string
}

// NewSavesState cria o estado da tela de saves.
func NewSavesState(saves []storage.Save) *SavesState {
	return &SavesState{
		Saves:    saves,
		Selected: 0,
	}
}

// SelectedSave retorna o save selecionado ou nil se a lista estiver vazia.
func (s *SavesState) SelectedSave() *storage.Save {
	if len(s.Saves) == 0 || s.Selected < 0 || s.Selected >= len(s.Saves) {
		return nil
	}
	save := s.Saves[s.Selected]
	return &save
}

// SetSaves atualiza a lista mantendo a seleção em um índice válido.
func (s *SavesState) SetSaves(saves []storage.Save) {
	s.Saves = saves
	if len(s.Saves) == 0 {
		s.Selected = 0
		return
	}
	if s.Selected >= len(s.Saves) {
		s.Selected = len(s.Saves) - 1
	}
	if s.Selected < 0 {
		s.Selected = 0
	}
}

// HandleKey processa navegação e ações na tela de saves.
func (s *SavesState) HandleKey(ev *tcell.EventKey) SavesAction {
	if ev == nil {
		return SavesNone
	}

	if s.Renaming {
		switch ev.Key() {
		case tcell.KeyEsc:
			s.Renaming = false
			s.RenameInput = ""
		case tcell.KeyBackspace, tcell.KeyBackspace2:
			if len(s.RenameInput) > 0 {
				_, size := utf8.DecodeLastRuneInString(s.RenameInput)
				s.RenameInput = s.RenameInput[:len(s.RenameInput)-size]
			}
		case tcell.KeyEnter:
			s.Renaming = false
			if strings.TrimSpace(s.RenameInput) != "" {
				return SavesRename
			}
		case tcell.KeyRune:
			if utf8.RuneCountInString(s.RenameInput) < 24 {
				s.RenameInput += ev.Str()
			}
		}
		return SavesNone
	}

	switch ev.Key() {
	case tcell.KeyEsc:
		return SavesBack
	case tcell.KeyDelete:
		if len(s.Saves) > 0 {
			return SavesDelete
		}
	case tcell.KeyUp:
		if len(s.Saves) > 0 {
			s.Selected = (s.Selected - 1 + len(s.Saves)) % len(s.Saves)
		}
	case tcell.KeyDown:
		if len(s.Saves) > 0 {
			s.Selected = (s.Selected + 1) % len(s.Saves)
		}
	case tcell.KeyEnter:
		if len(s.Saves) > 0 {
			return SavesLoad
		}
		return SavesBack
	case tcell.KeyRune:
		switch ev.Str() {
		case "w", "W":
			if len(s.Saves) > 0 {
				s.Selected = (s.Selected - 1 + len(s.Saves)) % len(s.Saves)
			}
		case "s", "S":
			if len(s.Saves) > 0 {
				s.Selected = (s.Selected + 1) % len(s.Saves)
			}
		case " ":
			if len(s.Saves) > 0 {
				return SavesLoad
			}
		case "d", "D":
			if len(s.Saves) > 0 {
				return SavesDelete
			}
		case "c", "C":
			if len(s.Saves) > 0 {
				return SavesDuplicate
			}
		case "r", "R":
			if save := s.SelectedSave(); save != nil {
				s.Renaming = true
				s.RenameInput = save.Name
			}
		}
	}
	return SavesNone
}

// RenderSaves renderiza a tela de seleção de saves.
func RenderSaves(s tcell.Screen, state *SavesState, width, height int) {
	if s == nil || state == nil || width <= 0 || height <= 0 {
		return
	}
	theme := DefaultTheme()

	boxW := width - 6
	if boxW > 70 {
		boxW = 70
	}
	if boxW < 28 {
		boxW = width
	}
	boxH := len(state.Saves)*2 + 6
	if state.Renaming {
		boxH += 2
	}
	if boxH < 9 {
		boxH = 9
	}
	if boxH > height-2 {
		boxH = height - 2
	}
	boxX := (width - boxW) / 2
	boxY := (height - boxH) / 2

	DrawBox(s, boxX, boxY, boxW, boxH, theme.Title)
	DrawText(s, boxX+2, boxY, theme.Title, " Continuar — Saves ")

	if len(state.Saves) == 0 {
		DrawCentered(s, boxY+boxH/2-1, width, theme.Hint, "Nenhum save encontrado.")
		DrawCentered(s, boxY+boxH-2, width, theme.Hint, "[ESC/Enter] voltar")
		return
	}

	y := boxY + 2
	for i, save := range state.Saves {
		if y >= boxY+boxH-3 {
			break
		}
		prefix := "  "
		st := theme.Base
		if i == state.Selected {
			prefix = "▸ "
			st = theme.Selected
		}
		updated := ""
		if !save.UpdatedAt.IsZero() {
			updated = save.UpdatedAt.Local().Format("02/01 15:04")
		}
		line := fmt.Sprintf("%sSlot %d | %s | %s Nv.%d | %d ouro %s",
			prefix, save.Slot, save.Name, strings.ToUpper(save.Profession), save.Level, save.Gold, updated)
		maxLen := boxW - 4
		if len(line) > maxLen && maxLen > 3 {
			line = line[:maxLen-1] + "…"
		}
		DrawText(s, boxX+2, y, st, line)
		y += 2
	}

	if state.Renaming {
		DrawText(s, boxX+2, boxY+boxH-4, theme.Accent, "Novo apelido: "+state.RenameInput+"_")
		DrawText(s, boxX+2, boxY+boxH-2, theme.Hint, "[Enter] salvar apelido  [ESC] cancelar")
		return
	}

	DrawText(s, boxX+2, boxY+boxH-2, theme.Hint, "[Enter] jogar [R] apelido [C] duplicar [D] apagar [ESC] voltar")
}
