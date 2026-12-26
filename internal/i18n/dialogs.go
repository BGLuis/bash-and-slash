package i18n

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const DefaultLang = "pt-br"

// LoadEvent loads a dialog JSON file from <baseDir>/<lang>/<event>.json.
// If the requested language file does not exist and lang != DefaultLang, it falls back to DefaultLang.
func LoadEvent(baseDir, lang, event string) (map[string]string, error) {
	if lang == "" {
		lang = DefaultLang
	}

	path := filepath.Join(baseDir, lang, event+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) && lang != DefaultLang {
			fallbackPath := filepath.Join(baseDir, DefaultLang, event+".json")
			data, err = os.ReadFile(fallbackPath)
			if err != nil {
				return nil, fmt.Errorf("load dialog event %q (lang %q, fallback %q): %w", event, lang, DefaultLang, err)
			}
			path = fallbackPath
		} else {
			return nil, fmt.Errorf("load dialog event %q (lang %q): %w", event, lang, err)
		}
	}

	var dialogs map[string]string
	if err := json.Unmarshal(data, &dialogs); err != nil {
		return nil, fmt.Errorf("parse dialog file %q: %w", path, err)
	}

	return dialogs, nil
}
