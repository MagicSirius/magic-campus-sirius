package npc

import (
	"encoding/json"
	"os"
	"testing"
)

type legend1951QuestionFixture struct {
	ID           int      `json:"id"`
	Question     string   `json:"question"`
	Options      []string `json:"options"`
	CorrectIndex int      `json:"correctIndex"`
}

func TestLegend1951QuestionBankIntegrity(t *testing.T) {
	data, err := os.ReadFile("legend_1951_questions.json")
	if err != nil {
		t.Fatalf("read question bank: %v", err)
	}

	var questions []legend1951QuestionFixture
	if err := json.Unmarshal(data, &questions); err != nil {
		t.Fatalf("decode question bank: %v", err)
	}
	if len(questions) != 50 {
		t.Fatalf("expected 50 questions, got %d", len(questions))
	}

	seenIDs := make(map[int]struct{}, len(questions))
	for _, q := range questions {
		if q.ID <= 0 || q.Question == "" {
			t.Errorf("question has invalid id or empty prompt: %+v", q)
		}
		if _, exists := seenIDs[q.ID]; exists {
			t.Errorf("duplicate question id %d", q.ID)
		}
		seenIDs[q.ID] = struct{}{}

		if len(q.Options) != 4 {
			t.Errorf("question %d: expected exactly 4 options, got %d", q.ID, len(q.Options))
			continue
		}
		seenOptions := make(map[string]struct{}, 4)
		for _, option := range q.Options {
			if option == "" {
				t.Errorf("question %d: empty option", q.ID)
			}
			if _, exists := seenOptions[option]; exists {
				t.Errorf("question %d: duplicate option %q", q.ID, option)
			}
			seenOptions[option] = struct{}{}
		}
		if q.CorrectIndex < 0 || q.CorrectIndex >= len(q.Options) {
			t.Errorf("question %d: correctIndex %d is outside the four options", q.ID, q.CorrectIndex)
		}
	}
}
