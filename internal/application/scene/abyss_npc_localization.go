package scene

// localizedAbyssNPCName translates the NPCs belonging to the Abyss dungeon.
// The source game-data names remain unchanged in the database; localization is
// applied only to the client scene payload.
func localizedAbyssNPCName(npcID int, original string) string {
	switch npcID {
	case 200:
		return "Emissário de Abertura de Masmorras"
	case 1559:
		return "Emissário de Teletransporte do Abismo"
	case 1560, 1568, 1570, 1580:
		return "Alma da Princesa Kamera"
	default:
		return original
	}
}
