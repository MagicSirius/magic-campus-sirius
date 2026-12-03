package quest

// Class advancement is represented by the original type-1 quest chains in
// TBL_QUEST, not by every type-3 quest. Each stage consists of one
// class-specific 3-1 quest plus the shared 3-2 and 3-3 quests.
var classPromotionQuestIDs = map[int]map[int]int{
	1: {1: 686, 2: 143, 3: 2464},
	2: {1: 687, 2: 287, 3: 2465},
	3: {1: 688, 2: 639, 3: 2466},
	4: {1: 690, 2: 640, 3: 2467},
	5: {1: 689, 2: 643, 3: 2468},
	6: {1: 691, 2: 644, 3: 2469},
	// Fourth promotion: Expert / Profissional.
	7: {1: 4038, 2: 4039, 3: 4040, 4: 4041, 5: 4042, 6: 4043},
	// Fifth promotion: Master.
	8: {1: 5407, 2: 5408, 3: 5409, 4: 5410, 5: 5411, 6: 5412},
}

func isClassProgressionQuestID(questID int) bool {
	for _, stages := range classPromotionQuestIDs {
		for _, id := range stages {
			if id == questID {
				return true
			}
		}
	}
	return questID == 645 || questID == 677 || questID == 2470 || questID == 2471 ||
		questID == 4044 || questID == 4045 || questID == 5413 || questID == 5414
}

func classRankFromCompletedQuestIDs(classID int, completedIDs []int) int {
	stages, ok := classPromotionQuestIDs[classID]
	if !ok || classID < 1 || classID > 6 {
		return 0
	}
	completed := make(map[int]bool, len(completedIDs))
	for _, id := range completedIDs {
		completed[id] = true
	}

	rank := 0
	if completed[stages[1]] {
		rank = 1
	}
	if completed[stages[2]] && completed[645] && completed[677] {
		rank = 2
	}
	if completed[stages[3]] && completed[2470] && completed[2471] {
		rank = 3
	}
	if completed[stages[4]] && completed[4044] && completed[4045] {
		rank = 4
	}
	if completed[stages[5]] && completed[5413] && completed[5414] {
		rank = 5
	}
	return rank
}
