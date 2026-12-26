package i18n

import (
	"path/filepath"
	"testing"
)

var expectedEvents = []string{
	"menu",
	"god_intro",
	"tutorial",
	"farm",
	"shops",
	"endings",
}

func TestLoadPTBRDialogs(t *testing.T) {
	baseDir := filepath.Join("..", "..", "assets", "dialogs")

	for _, event := range expectedEvents {
		t.Run(event, func(t *testing.T) {
			dialogs, err := LoadEvent(baseDir, "pt-br", event)
			if err != nil {
				t.Fatalf("expected event %q to load without error, got: %v", event, err)
			}
			if len(dialogs) == 0 {
				t.Fatalf("expected event %q to contain at least one entry", event)
			}
			for key, value := range dialogs {
				if key == "" || value == "" {
					t.Errorf("event %q has empty key or value: key=%q value=%q", event, key, value)
				}
			}
		})
	}
}

func TestLoadEventFallbackToDefaultLang(t *testing.T) {
	baseDir := filepath.Join("..", "..", "assets", "dialogs")

	dialogs, err := LoadEvent(baseDir, "xx-unknown", "menu")
	if err != nil {
		t.Fatalf("expected fallback to pt-br to succeed, got: %v", err)
	}
	if dialogs["title"] == "" {
		t.Fatalf("expected non-empty title from fallback dialog")
	}
}

func TestLoadEventMissingReturnsError(t *testing.T) {
	baseDir := filepath.Join("..", "..", "assets", "dialogs")

	if _, err := LoadEvent(baseDir, "pt-br", "nonexistent"); err == nil {
		t.Fatal("expected error for missing event, got nil")
	}
}
