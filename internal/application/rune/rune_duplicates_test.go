package rune

import (
	"context"
	"fmt"
	"strconv"
	"testing"
)

type recoveryTestTx struct{}

func (recoveryTestTx) RunInCharacterTransaction(
	ctx context.Context, id int64,
	fn func(context.Context) error,
) error {
	return fn(ctx)
}

type recoveryTestWriter struct {
	*fakeSlotWriter
}

func (w recoveryTestWriter) DecoInfoWire(
	ctx context.Context, id int64,
) (map[string]interface{}, error) {
	result := map[string]interface{}{}
	for pos, slots := range w.slots {
		row := map[string]interface{}{}
		for idx, runeID := range slots {
			row[fmt.Sprintf("r%d", idx+1)] = strconv.Itoa(runeID)
		}
		result[strconv.Itoa(pos)] = row
	}
	return result, nil
}

func TestRecoverDuplicateRunes(t *testing.T) {
	for _, full := range []bool{false, true} {
		t.Run(fmt.Sprintf("full=%v", full), func(t *testing.T) {
			ctx := context.Background()
			svc := newService(newJSONRepo())
			w := newFakeSlotWriter()
			svc.SetDecoRuneSlotWriter(recoveryTestWriter{w})
			svc.SetTransactionRunner(recoveryTestTx{})
			svc.SetRuneGameData(newGameData())

			bag := defaultRuneBag()
			if full {
				for i := 0; i < MaxRuneBagSlots; i++ {
					bag.ChaBag[strconv.Itoa(i)] = RuneSlot{
						N: 1, R: 11901,
					}
				}
			}
			if err := svc.SaveRuneBag(ctx, testCharID, bag); err != nil {
				t.Fatal(err)
			}

			for pos := 1; pos <= 4; pos++ {
				w.slots[pos] = map[int]int{
					0: 11901, 2: 11902,
					1: 11920, 3: 11920,
				}
				w.n[pos] = 4
			}

			want := 8
			if full {
				want = 4
			}

			n, err := svc.RecoverDuplicateRunes(ctx, testCharID)
			if err != nil || n != want {
				t.Fatalf("recovered=%d want=%d err=%v", n, want, err)
			}

			for pos := 1; pos <= 4; pos++ {
				if w.slots[pos][0] != 11901 ||
					w.slots[pos][1] != 11920 ||
					w.slots[pos][3] != 0 {
					t.Fatalf("invalid relic %d: %v", pos, w.slots[pos])
				}
				if !full && w.slots[pos][2] != 0 {
					t.Fatal("duplicate not removed")
				}
				if full && w.slots[pos][2] != 11902 {
					t.Fatal("rune lost with full bag")
				}
			}

			bag, err = svc.GetRuneBag(ctx, testCharID)
			if err != nil {
				t.Fatal(err)
			}

			count := 0
			for _, slot := range bag.PetBag {
				if slot.R == 11920 {
					count += slot.N
				}
			}
			if count != 4 {
				t.Fatalf("pet runes returned=%d want=4", count)
			}

			count = 0
			for _, slot := range bag.ChaBag {
				if slot.R == 11902 {
					count += slot.N
				}
			}
			expected := 4
			if full {
				expected = 0
			}
			if count != expected {
				t.Fatalf("character runes returned=%d want=%d", count, expected)
			}

			n, err = svc.RecoverDuplicateRunes(ctx, testCharID)
			if err != nil || n != 0 {
				t.Fatalf("repeated recovery: n=%d err=%v", n, err)
			}
		})
	}
}
