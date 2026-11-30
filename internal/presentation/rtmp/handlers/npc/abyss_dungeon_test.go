package npc

import "testing"

func TestParseAbyssDungeonEntryFuncID(t *testing.T) {
	tests := []struct {
		name       string
		funcID     string
		wantNPC    int
		wantDiff   int
		wantOK     bool
	}{
		{"reject quest opener as entry", "abyss_dungeon_enter_200_1", 0, 0, false},
		{"reject quest opener normal", "abyss_dungeon_enter_200_2", 0, 0, false},
		{"reject quest opener nightmare", "abyss_dungeon_enter_200_3", 0, 0, false},
		{"easy inner gate", "abyss_dungeon_enter_1559_1", 1559, 1, true},
		{"normal inner gate", "abyss_dungeon_enter_1559_2", 1559, 2, true},
		{"nightmare inner gate", "abyss_dungeon_enter_1559_3", 1559, 3, true},
		{"difficulty below range", "abyss_dungeon_enter_200_0", 0, 0, false},
		{"difficulty above range", "abyss_dungeon_enter_200_4", 0, 0, false},
		{"unknown npc", "abyss_dungeon_enter_999_1", 0, 0, false},
		{"missing difficulty", "abyss_dungeon_enter_200", 0, 0, false},
		{"extra argument", "abyss_dungeon_enter_200_1_extra", 0, 0, false},
		{"not dungeon action", "abyss_dungeon_guide_200", 0, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotNPC, gotDiff, gotOK := parseAbyssDungeonEntryFuncID(tt.funcID)
			if gotNPC != tt.wantNPC || gotDiff != tt.wantDiff || gotOK != tt.wantOK {
				t.Fatalf("parseAbyssDungeonEntryFuncID(%q) = (%d, %d, %v), want (%d, %d, %v)",
					tt.funcID, gotNPC, gotDiff, gotOK, tt.wantNPC, tt.wantDiff, tt.wantOK)
			}
		})
	}
}

func TestAbyssDungeonDifficultyName(t *testing.T) {
	for difficulty, want := range map[int]string{1: "Fácil", 2: "Normal", 3: "Pesadelo"} {
		if got := abyssDungeonDifficultyName(difficulty); got != want {
			t.Fatalf("difficulty %d = %q, want %q", difficulty, got, want)
		}
	}
}
