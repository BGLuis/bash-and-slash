package storage

import (
	"path/filepath"
	"testing"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	store, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
	})
	return store
}

func TestHasSaveAndSaveLoadGame(t *testing.T) {
	store := openTestStore(t)

	has, err := store.HasSave()
	if err != nil {
		t.Fatalf("HasSave() error = %v", err)
	}
	if has {
		t.Fatalf("HasSave() = true before saving, want false")
	}

	got, err := store.LoadGame(1)
	if err != nil {
		t.Fatalf("LoadGame(1) error = %v", err)
	}
	if got != nil {
		t.Fatalf("LoadGame(1) = %+v, want nil", got)
	}

	if err := store.SaveGame(1, "Aria", "Warrior", 2, 120, `{"hp":80}`); err != nil {
		t.Fatalf("SaveGame() error = %v", err)
	}

	has, err = store.HasSave()
	if err != nil {
		t.Fatalf("HasSave() after save error = %v", err)
	}
	if !has {
		t.Fatalf("HasSave() = false after saving, want true")
	}

	got, err = store.LoadGame(1)
	if err != nil {
		t.Fatalf("LoadGame(1) error = %v", err)
	}
	if got == nil {
		t.Fatalf("LoadGame(1) = nil, want save")
	}
	if got.Slot != 1 || got.Name != "Aria" || got.Profession != "Warrior" || got.Level != 2 || got.Gold != 120 || got.DataJSON != `{"hp":80}` {
		t.Fatalf("LoadGame(1) = %+v, unexpected fields", got)
	}
	if got.UpdatedAt.IsZero() {
		t.Fatalf("LoadGame(1).UpdatedAt is zero")
	}

	// Upsert same slot
	if err := store.SaveGame(1, "Aria", "Knight", 3, 250, `{"hp":100}`); err != nil {
		t.Fatalf("SaveGame() upsert error = %v", err)
	}
	got, err = store.LoadGame(1)
	if err != nil {
		t.Fatalf("LoadGame(1) after upsert error = %v", err)
	}
	if got.Profession != "Knight" || got.Level != 3 || got.Gold != 250 || got.DataJSON != `{"hp":100}` {
		t.Fatalf("LoadGame(1) after upsert = %+v, unexpected fields", got)
	}
}

func TestSettings(t *testing.T) {
	store := openTestStore(t)

	val, ok, err := store.GetSetting("theme")
	if err != nil {
		t.Fatalf("GetSetting() error = %v", err)
	}
	if ok || val != "" {
		t.Fatalf("GetSetting(missing) = (%q, %v), want (\"\", false)", val, ok)
	}

	if err := store.SetSetting("theme", "dark"); err != nil {
		t.Fatalf("SetSetting() error = %v", err)
	}
	val, ok, err = store.GetSetting("theme")
	if err != nil {
		t.Fatalf("GetSetting() error = %v", err)
	}
	if !ok || val != "dark" {
		t.Fatalf("GetSetting(theme) = (%q, %v), want (\"dark\", true)", val, ok)
	}

	if err := store.SetSetting("theme", "retro"); err != nil {
		t.Fatalf("SetSetting() update error = %v", err)
	}
	val, ok, err = store.GetSetting("theme")
	if err != nil {
		t.Fatalf("GetSetting() after update error = %v", err)
	}
	if !ok || val != "retro" {
		t.Fatalf("GetSetting(theme) after update = (%q, %v), want (\"retro\", true)", val, ok)
	}
}
