package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Difficulty representa os multiplicadores de balanceamento de uma dificuldade.
type Difficulty struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	EnemyHPMult  float64 `json:"enemy_hp_mult"`
	EnemyDmgMult float64 `json:"enemy_dmg_mult"`
	GoldMult     float64 `json:"gold_mult"`
	XPMod        float64 `json:"xp_mult"`
}

type difficultyFile struct {
	Difficulties []Difficulty `json:"difficulties"`
}

// LoadDifficulties carrega a lista de dificuldades de <baseDir>/difficulties.json.
func LoadDifficulties(baseDir string) ([]Difficulty, error) {
	path := filepath.Join(baseDir, "difficulties.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read difficulties config: %w", err)
	}
	var file difficultyFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parse difficulties config: %w", err)
	}
	if len(file.Difficulties) == 0 {
		return nil, fmt.Errorf("difficulties config is empty: %s", path)
	}
	return file.Difficulties, nil
}
