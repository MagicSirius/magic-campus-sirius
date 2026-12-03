package quest

import "testing"

func TestClassRankFromCompletedQuestIDs(t *testing.T) {
	tests := []struct {
		name string
		classID int
		completed []int
		want int
	}{
		{name: "first promotion", classID: 2, completed: []int{687}, want: 1},
		{name: "second promotion requires all three quests", classID: 2, completed: []int{687, 287, 645}, want: 1},
		{name: "second promotion complete", classID: 2, completed: []int{687, 287, 645, 677}, want: 2},
		{name: "third promotion complete", classID: 2, completed: []int{687, 287, 645, 677, 2465, 2470, 2471}, want: 3},
		{name: "fourth promotion requires all three quests", classID: 2, completed: []int{687, 287, 645, 677, 2465, 2470, 2471, 4039, 4044}, want: 3},
		{name: "fourth promotion complete", classID: 2, completed: []int{687, 287, 645, 677, 2465, 2470, 2471, 4039, 4044, 4045}, want: 4},
		{name: "fifth promotion complete", classID: 2, completed: []int{687, 287, 645, 677, 2465, 2470, 2471, 4039, 4044, 4045, 5408, 5413, 5414}, want: 5},
		{name: "later promotion cannot skip first rank", classID: 2, completed: []int{2465, 2470, 2471, 4039, 4044, 4045, 5408, 5413, 5414}, want: 0},
		{name: "later promotion cannot skip middle rank", classID: 2, completed: []int{687, 287, 645, 677, 4039, 4044, 4045}, want: 2},
		{name: "wrong class quest does not promote", classID: 2, completed: []int{686}, want: 0},
		{name: "unknown class does not promote", classID: 99, completed: []int{687, 287, 645, 677}, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := classRankFromCompletedQuestIDs(tt.classID, tt.completed); got != tt.want {
				t.Fatalf("classRankFromCompletedQuestIDs() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestIsClassProgressionQuestID(t *testing.T) {
	for _, id := range []int{686, 687, 143, 287, 645, 677, 2464, 2470, 2471, 4038, 4044, 4045, 5407, 5413, 5414} {
		if !isClassProgressionQuestID(id) {
			t.Errorf("quest %d should be a class progression quest", id)
		}
	}
	for _, id := range []int{1, 160, 9100} {
		if isClassProgressionQuestID(id) {
			t.Errorf("quest %d should not be a class progression quest", id)
		}
	}
}

func TestRequiredClassPromotionRank(t *testing.T) {
	cases := []struct{ classID, questID, want int }{
		{2, 687, 1}, {2, 677, 2}, {2, 645, 2}, {2, 287, 2},
		{2, 2471, 3}, {2, 2470, 3}, {2, 2465, 3},
		{2, 4045, 4}, {2, 4044, 4}, {2, 4039, 4},
		{2, 5414, 5}, {2, 5413, 5}, {2, 5408, 5},
		{2, 9999, 0}, {99, 687, 0},
	}
	for _, tc := range cases {
		if got := requiredClassPromotionRank(tc.classID, tc.questID); got != tc.want {
			t.Errorf("requiredClassPromotionRank(%d, %d) = %d, want %d", tc.classID, tc.questID, got, tc.want)
		}
	}
}

func TestCanAccessClassPromotionQuestRequiresPreviousCompletedRank(t *testing.T) {
	cases := []struct {
		name string
		classID, questID int
		completed []int
		want bool
	}{
		{name: "first rank is available", classID: 2, questID: 687, want: true},
		{name: "intermediate requires beginner", classID: 2, questID: 287, completed: []int{687}, want: true},
		{name: "intermediate blocked without beginner", classID: 2, questID: 287, completed: []int{287, 645, 677}, want: false},
		{name: "advanced requires intermediate chain", classID: 2, questID: 2465, completed: []int{687, 287, 645, 677}, want: true},
		{name: "professional blocked without advanced chain", classID: 2, questID: 4039, completed: []int{687, 287, 645, 677, 4039, 4044, 4045}, want: false},
		{name: "master requires professional chain", classID: 2, questID: 5408, completed: []int{687, 287, 645, 677, 2465, 2470, 2471, 4039, 4044, 4045}, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := canAccessClassPromotionQuest(tc.classID, tc.questID, tc.completed); got != tc.want {
				t.Fatalf("canAccessClassPromotionQuest() = %v, want %v", got, tc.want)
			}
		})
	}
}
