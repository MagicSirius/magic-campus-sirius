package quest

// Class advancement is represented by the original type-1 quest chains in
// TBL_QUEST, not by every type-3 quest. Each stage consists of one
// class-specific 3-1 quest plus the shared 3-2 and 3-3 quests.
var classPromotionQuestIDs = map[int]map[int]int{
	1: {1: 686, 2: 143, 3: 2464, 4: 4038, 5: 5407},
	2: {1: 687, 2: 287, 3: 2465, 4: 4039, 5: 5408},
	3: {1: 688, 2: 639, 3: 2466, 4: 4040, 5: 5409},
	4: {1: 690, 2: 640, 3: 2467, 4: 4041, 5: 5410},
	5: {1: 689, 2: 643, 3: 2468, 4: 4042, 5: 5411},
	6: {1: 691, 2: 644, 3: 2469, 4: 4043, 5: 5412},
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

// requiredClassPromotionRank returns the rank the character must already hold
// before accepting any quest belonging to the next promotion chain.
func requiredClassPromotionRank(classID, questID int) int {
	stages, ok := classPromotionQuestIDs[classID]
	if !ok {
		return 0
	}
	for rank, id := range stages {
		if id == questID {
			return rank
		}
	}
	shared := map[int]int{
		677: 2, 645: 2,
		2471: 3, 2470: 3,
		4045: 4, 4044: 4,
		5414: 5, 5413: 5,
	}
	return shared[questID]
}

// Promotion is strictly sequential: a later completed chain cannot skip an
// earlier rank, even if stale or imported quest history contains later IDs.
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
	for next := 1; next <= 5; next++ {
		if !completed[stages[next]] {
			break
		}
		switch next {
		case 2:
			if !completed[645] || !completed[677] {
				return rank
			}
		case 3:
			if !completed[2470] || !completed[2471] {
				return rank
			}
		case 4:
			if !completed[4044] || !completed[4045] {
				return rank
			}
		case 5:
			if !completed[5413] || !completed[5414] {
				return rank
			}
		}
		rank = next
	}
	return rank
}

func canAccessClassPromotionQuest(classID, questID int, completedIDs []int) bool {
	requiredRank := requiredClassPromotionRank(classID, questID)
	return requiredRank == 0 || classRankFromCompletedQuestIDs(classID, completedIDs) >= requiredRank-1
}
