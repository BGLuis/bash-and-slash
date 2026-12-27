package main

import (
	"encoding/json"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/BGLuis/bash-and-slash/internal/config"
	"github.com/BGLuis/bash-and-slash/internal/i18n"
	"github.com/BGLuis/bash-and-slash/internal/input"
	"github.com/BGLuis/bash-and-slash/internal/storage"
	"github.com/BGLuis/bash-and-slash/internal/ui"
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

const targetFPS = 60

type screenID int

const (
	screenMenu screenID = iota
	screenOptions
	screenNewGame
	screenGodCinematic
	screenSaves
	screenGame
)

func loadSettings(store *storage.Store) ui.Settings {
	cfg := ui.DefaultSettings()
	if v, ok, err := store.GetSetting("language"); err == nil && ok {
		cfg.Language = v
	}
	if v, ok, err := store.GetSetting("volume_music"); err == nil && ok {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.MusicVolume = n
		}
	}
	if v, ok, err := store.GetSetting("volume_enemies"); err == nil && ok {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.EnemyVolume = n
		}
	}
	if v, ok, err := store.GetSetting("volume_dialogs"); err == nil && ok {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.DialogVolume = n
		}
	}
	return cfg
}

func saveSettings(store *storage.Store, cfg ui.Settings) {
	_ = store.SetSetting("language", cfg.Language)
	_ = store.SetSetting("volume_music", strconv.Itoa(cfg.MusicVolume))
	_ = store.SetSetting("volume_enemies", strconv.Itoa(cfg.EnemyVolume))
	_ = store.SetSetting("volume_dialogs", strconv.Itoa(cfg.DialogVolume))
}

func main() {
	dbPath, err := storage.DefaultDBPath()
	if err != nil {
		log.Fatalf("resolve db path: %v", err)
	}
	store, err := storage.Open(dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer store.Close()

	hasSave, err := store.HasSave()
	if err != nil {
		log.Fatalf("check save: %v", err)
	}

	s, err := tcell.NewScreen()
	if err != nil {
		log.Fatalf("create screen: %v", err)
	}
	if err := s.Init(); err != nil {
		log.Fatalf("init screen: %v", err)
	}

	defer func() {
		maybePanic := recover()
		s.Fini()
		if maybePanic != nil {
			panic(maybePanic)
		}
	}()

	defStyle := tcell.StyleDefault.Background(color.Reset).Foreground(color.Reset)
	s.SetStyle(defStyle)

	diffs, err := config.LoadDifficulties("assets/config")
	if err != nil {
		log.Fatalf("load difficulties: %v", err)
	}

	current := screenMenu
	menu := ui.NewMenuState(hasSave)
	options := ui.NewOptionsState(loadSettings(store))
	newGame := ui.NewNewGameState(diffs)
	godCinematic := ui.NewGodCinematicState()
	savesMenu := ui.NewSavesState(nil)
	game := ui.NewGamePlayState("Aventureiro", "clt", 1, 0, "")
	pad := input.OpenAllJoysticks()
	defer pad.Close()
	var transition *ui.Transition

	startTransition := func(next screenID) {
		transition = ui.DefaultTransition(func() {
			current = next
		})
	}

	saveIntro := func() {
		powerInput := strings.TrimSpace(godCinematic.PlayerInput)
		payload, _ := json.Marshal(map[string]string{
			"scene":       "landing",
			"power_input": powerInput,
		})
		if err := store.SaveGame(1, "Aventureiro", godCinematic.ProfessionID, 1, 0, string(payload)); err == nil {
			menu = ui.NewMenuState(true)
		}
		game = ui.NewGamePlayState("Aventureiro", godCinematic.ProfessionID, 1, 0, powerInput)
	}

	ticker := time.NewTicker(time.Second / targetFPS)
	defer ticker.Stop()

	w, h := s.Size()
	lastTick := time.Now()

	handleKey := func(ev *tcell.EventKey) bool {
		if transition.Active() {
			return false
		}
		switch current {
		case screenMenu:
			switch menu.HandleKey(ev) {
			case ui.MenuQuit:
				return true
			case ui.MenuStart:
				current = screenNewGame
			case ui.MenuOptions:
				startTransition(screenOptions)
			case ui.MenuContinue:
				saves, _ := store.ListSaves()
				savesMenu = ui.NewSavesState(saves)
				startTransition(screenSaves)
			}
		case screenNewGame:
			switch newGame.HandleKey(ev) {
			case ui.NewGameCancel:
				current = screenMenu
			case ui.NewGameConfirm:
				dialogs, _ := i18n.LoadEvent("assets/dialogs", options.Settings.Language, "god_intro")
				godCinematic.Reset()
				godCinematic.Configure(newGame.SelectedProfession().ID, dialogs)
				startTransition(screenGodCinematic)
			}
		case screenGodCinematic:
			if godCinematic.HandleKey(ev) == ui.GodCinematicDone {
				saveIntro()
				startTransition(screenGame)
			}
		case screenSaves:
			switch savesMenu.HandleKey(ev) {
			case ui.SavesBack:
				startTransition(screenMenu)
			case ui.SavesLoad:
				if save := savesMenu.SelectedSave(); save != nil {
					var data map[string]string
					_ = json.Unmarshal([]byte(save.DataJSON), &data)
					game = ui.NewGamePlayState(save.Name, save.Profession, save.Level, save.Gold, data["power_input"])
					startTransition(screenGame)
				}
			case ui.SavesDelete:
				if save := savesMenu.SelectedSave(); save != nil {
					_ = store.DeleteSave(save.Slot)
					saves, _ := store.ListSaves()
					savesMenu.SetSaves(saves)
					menu = ui.NewMenuState(len(saves) > 0)
				}
			case ui.SavesDuplicate:
				if save := savesMenu.SelectedSave(); save != nil {
					_, _ = store.DuplicateSave(save.Slot)
					saves, _ := store.ListSaves()
					savesMenu.SetSaves(saves)
					menu = ui.NewMenuState(len(saves) > 0)
				}
			case ui.SavesRename:
				if save := savesMenu.SelectedSave(); save != nil {
					_ = store.RenameSave(save.Slot, strings.TrimSpace(savesMenu.RenameInput))
					saves, _ := store.ListSaves()
					savesMenu.SetSaves(saves)
				}
			}
		case screenGame:
			if game.HandleKey(ev) == ui.GameBackToMenu {
				startTransition(screenMenu)
			}
		case screenOptions:
			switch options.HandleKey(ev) {
			case ui.OptionsChanged:
				saveSettings(store, options.Settings)
			case ui.OptionsBack:
				startTransition(screenMenu)
			}
		}
		return false
	}

	for {
		select {
		case pev := <-pad.Events():
			var kev *tcell.EventKey
			switch pev {
			case input.PadUp:
				kev = tcell.NewEventKey(tcell.KeyUp, "", tcell.ModNone)
			case input.PadDown:
				kev = tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone)
			case input.PadLeft:
				kev = tcell.NewEventKey(tcell.KeyLeft, "", tcell.ModNone)
			case input.PadRight:
				kev = tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone)
			case input.PadConfirm:
				kev = tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone)
			case input.PadBack:
				kev = tcell.NewEventKey(tcell.KeyEsc, "", tcell.ModNone)
			}
			if kev != nil && handleKey(kev) {
				return
			}
		case ev := <-s.EventQ():
			switch ev := ev.(type) {
			case *tcell.EventResize:
				w, h = ev.Size()
				s.Sync()
			case *tcell.EventKey:
				if handleKey(ev) {
					return
				}
			}
		case now := <-ticker.C:
			dt := now.Sub(lastTick)
			lastTick = now
			if transition.Active() {
				transition.Update(dt)
			} else if current == screenGodCinematic {
				if godCinematic.Update(dt) == ui.GodCinematicDone {
					saveIntro()
					startTransition(screenGame)
				}
			} else if current == screenGame {
				ax, ay := pad.Axis()
				game.SetGamepadAxis(ax, ay)
				game.Update(dt)
			}

			s.Clear()
			switch current {
			case screenMenu:
				ui.RenderMenu(s, menu, w, h)
			case screenNewGame:
				ui.RenderMenu(s, menu, w, h)
				ui.RenderNewGameModal(s, newGame, w, h)
			case screenOptions:
				ui.RenderOptions(s, options, w, h)
			case screenGodCinematic:
				ui.RenderGodCinematic(s, godCinematic, w, h)
			case screenSaves:
				ui.RenderSaves(s, savesMenu, w, h)
			case screenGame:
				ui.RenderGame(s, game, w, h)
			}
			if transition.Active() {
				transition.Draw(s, w, h)
			}
			s.Show()
		}
	}
}
