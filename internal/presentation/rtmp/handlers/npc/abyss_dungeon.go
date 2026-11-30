package npc

import (
	"strconv"
	"strings"
)

func parseAbyssDungeonEntryFuncID(funcID string) (npcID, difficulty int, ok bool) {
	const prefix = "abyss_dungeon_enter_"
	if !strings.HasPrefix(funcID, prefix) {
		return 0, 0, false
	}
	parts := strings.Split(strings.TrimPrefix(funcID, prefix), "_")
	if len(parts) != 2 {
		return 0, 0, false
	}
	npcID, err := strconv.Atoi(parts[0])
	if err != nil || (npcID != 200 && npcID != 1559) {
		return 0, 0, false
	}
	difficulty, err = strconv.Atoi(parts[1])
	if err != nil || difficulty < 1 || difficulty > 3 {
		return 0, 0, false
	}
	return npcID, difficulty, true
}

func abyssDungeonDifficultyName(difficulty int) string {
	switch difficulty {
	case 1:
		return "Fácil"
	case 2:
		return "Normal"
	case 3:
		return "Pesadelo"
	default:
		return "desconhecida"
	}
}
