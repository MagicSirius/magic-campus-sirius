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
