package ui

import "time"

const StickWeaponID = "graveto"

// Weapon defines a generic weapon that can be equipped by the player,
// rendered in-world on swing, and attached to the character portrait.
type Weapon struct {
	ID            string
	Name          string
	Damage        int
	Range         float64
	Cooldown      time.Duration
	Glyph         rune
	PortraitLines []string
}

var weaponRegistry = map[string]Weapon{
	StickWeaponID: NewStickWeapon(),
}

// NewStickWeapon returns the starter Graveto weapon.
func NewStickWeapon() Weapon {
	return Weapon{
		ID:       StickWeaponID,
		Name:     "Graveto",
		Damage:   5,
		Range:    4.0,
		Cooldown: 350 * time.Millisecond,
		Glyph:    '/',
		PortraitLines: []string{
			"   /",
			"  / ",
			" /  ",
		},
	}
}

// StarterWeapons returns the list of default starter weapons.
func StarterWeapons() []Weapon {
	return []Weapon{NewStickWeapon()}
}

// RegisterWeapon adds or replaces a weapon in the registry by its ID.
func RegisterWeapon(w Weapon) {
	if w.ID == "" {
		return
	}
	weaponRegistry[w.ID] = w
}

// LookupWeapon retrieves a weapon from the registry by ID.
func LookupWeapon(id string) (Weapon, bool) {
	w, ok := weaponRegistry[id]
	return w, ok
}
