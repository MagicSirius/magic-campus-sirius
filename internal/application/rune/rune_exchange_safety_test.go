package rune

import (
	"context"
	"strconv"
	"testing"
)

func TestExchangeRune_PetBagRouting(t *testing.T) {
	svc := newService(newJSONRepo())
	gd := newGameData()

	gd.chips[502] = &RuneChipInfo{
		ChipID: 502,
		RuneID: 11920,
		Num:    5,
	}

	svc.SetRuneGameData(gd)
	ctx := context.Background()

	if err := svc.SaveChipBag(ctx, testCharID, map[string]ChipSlot{
		"1": {ChipID: "501", Num: 12},
		"2": {ChipID: "502", Num: 17},
	}); err != nil {
		t.Fatal(err)
	}

	result, err := svc.ExchangeRune(ctx, testCharID)
	if err != nil {
		t.Fatal(err)
	}

	if result.Converted != 5 {
		t.Fatalf("converted = %d, want 5", result.Converted)
	}

	bag, err := svc.GetRuneBag(ctx, testCharID)
	if err != nil {
		t.Fatal(err)
	}

	if bag.ChaBag["0"] != (RuneSlot{N: 2, R: 11901}) {
		t.Fatal("incorrect character bag")
	}

	if bag.PetBag["0"] != (RuneSlot{N: 3, R: 11920}) {
		t.Fatal("incorrect pet bag")
	}

	if result.ChipBag["1"].Num != 2 ||
		result.ChipBag["2"].Num != 2 {
		t.Fatal("incorrect remaining chips")
	}
}

func TestExchangeRune_FullBagPreservesChips(t *testing.T) {
	svc := newService(newJSONRepo())
	gd := newGameData()

	gd.chips[502] = &RuneChipInfo{
		ChipID: 502,
		RuneID: 11920,
		Num:    5,
	}

	svc.SetRuneGameData(gd)
	ctx := context.Background()

	bag := RuneBag{
		ChaBag: map[string]RuneSlot{},
		PetBag: map[string]RuneSlot{},
	}

	for i := 0; i < MaxRuneBagSlots; i++ {
		bag.PetBag[strconv.Itoa(i)] = RuneSlot{
			N: 1,
			R: 11901,
		}
	}

	if err := svc.SaveRuneBag(ctx, testCharID, bag); err != nil {
		t.Fatal(err)
	}

	if err := svc.SaveChipBag(ctx, testCharID, map[string]ChipSlot{
		"1": {ChipID: "501", Num: 10},
		"2": {ChipID: "502", Num: 15},
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.ExchangeRune(ctx, testCharID); err == nil {
		t.Fatal("expected full bag rejection")
	}

	chips, err := svc.GetChipBag(ctx, testCharID)
	if err != nil {
		t.Fatal(err)
	}

	if chips["1"].Num != 10 || chips["2"].Num != 15 {
		t.Fatal("chips lost after failed exchange")
	}

	saved, err := svc.GetRuneBag(ctx, testCharID)
	if err != nil {
		t.Fatal(err)
	}

	if len(saved.ChaBag) != 0 ||
		len(saved.PetBag) != MaxRuneBagSlots {
		t.Fatal("bag changed after failed exchange")
	}
}
