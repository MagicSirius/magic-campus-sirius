package quest

import "testing"

func TestAggregateSpiritualityAutoRewardPlan(t *testing.T) {
	stages := make([]SpiritualityAutoStageReward, 10)
	for i := range stages {
		stages[i] = SpiritualityAutoStageReward{
			QuestID: 100 + (i % 3), // Repeated randomly selected stages are valid.
			Experience: 100,
			Money: int64(i + 1),
			MoneyType: 1 + (i % 2),
			Awards: []map[string]interface{}{{"type": 29, "item_id": 500 + i, "num": 1, "q": 0}},
		}
	}

	batch, err := AggregateSpiritualityAutoRewardPlan(stages)
	if err != nil {
		t.Fatalf("AggregateSpiritualityAutoRewardPlan() error = %v", err)
	}
	if batch.TotalExp != 1000 {
		t.Fatalf("TotalExp = %d, want 1000", batch.TotalExp)
	}
	if batch.Currencies[1] != 25 || batch.Currencies[2] != 30 {
		t.Fatalf("Currencies = %#v, want type 1=25 and type 2=30", batch.Currencies)
	}
	if batch.AwardCount != 10 {
		t.Fatalf("AwardCount = %d, want 10", batch.AwardCount)
	}
	if len(batch.AggregatedAwards) != 10 {
		t.Fatalf("AggregatedAwards = %d, want 10 distinct awards", len(batch.AggregatedAwards))
	}
	if len(batch.Stages) != 10 {
		t.Fatalf("Stages = %d, want 10", len(batch.Stages))
	}
}

func TestAggregateSpiritualityAutoRewardPlanRejectsIncompleteBatch(t *testing.T) {
	if _, err := AggregateSpiritualityAutoRewardPlan(make([]SpiritualityAutoStageReward, 9)); err == nil {
		t.Fatal("expected an error for an incomplete reward batch")
	}
}

func TestAggregateSpiritualityAutoRewardPlanRejectsInvalidStage(t *testing.T) {
	stages := make([]SpiritualityAutoStageReward, 10)
	for i := range stages {
		stages[i] = SpiritualityAutoStageReward{QuestID: i + 1}
	}
	stages[4].Experience = -1

	if _, err := AggregateSpiritualityAutoRewardPlan(stages); err == nil {
		t.Fatal("expected an error for a negative reward")
	}
}
