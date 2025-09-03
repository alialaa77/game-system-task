package characters

import "gameSystem/items"

type Stats struct {
	Health   int
	Strength int
	Defense  int
	Magic    int
}

type CharacterMethods interface {
	GetName() string
	GetStats() Stats
	EquipWeapon(w items.Weapon) error
	EquipArmor(a items.Armor) error
	ShowStats()
}
