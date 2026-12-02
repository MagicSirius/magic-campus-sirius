// Open-sourced by BaoLT

// Temporary-bag (Túi Tạm) payload builder shared by the getTBag RPC and the
// onChooseCharactor login snapshot so both emit identical tBag data.
package item

import (
	"strconv"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
)

func (s *Service) BuildTBagPayload(char *domainchar.Character, items []*domainitem.Item) map[string]interface{} {
	tempList := make(map[string]interface{})
	tempBag := make(map[string]interface{})
	mxTempBag := make(map[string]interface{})
	mxTempList := make(map[string]interface{})
	normalItemCount := 0
	mxItemCount := 0
	normalCapacity := 0
	mxCapacity := 0

	for _, it := range items {
		if it == nil || it.SlotType != domainitem.SlotTypeTempBag {
			continue
		}
		// Slots 80..84 are the five equipped utility-bag containers, not
		// content slots. The client expects tempBag[1..5].tid for these.
		if it.SlotIndex >= 80 && it.SlotIndex <= 84 {
			slot := it.SlotIndex - 79
			tpl := s.GetItemTemplate(it.TemplateID)
			capacity := 0
			if tpl != nil && int(tpl.Type) == 517 {
				capacity = int(tpl.ProplNum)
			}
			if capacity < 0 {
				capacity = 0
			}
			normalCapacity += capacity
			entry := map[string]interface{}{"tid": it.TemplateID, "ot": 0}
			if it.Properties != nil {
				if ot, ok := it.Properties["ot"]; ok {
					entry["ot"] = ot
				}
			}
			tempBag[strconv.Itoa(slot)] = entry
			continue
		}
		if it.SlotIndex >= 100 {
			// MX slots are stored with a 100 offset in the database, while
			// the Flash client indexes mx.tempList from 1.
			mxItemCount++
			mxTempList[strconv.Itoa(it.SlotIndex-100)] = s.BuildClientItemDTO(it)
			continue
		}

		normalItemCount++
		tempList[strconv.Itoa(it.SlotIndex)] = s.BuildClientItemDTO(it)
	}

	normalCount := 0
	mxCount := 0
	if char != nil {
		normalCount = min(max(char.TempBagSlots, 0), 5)
		mxCount = min(max(char.MxTempBagSlots, 0), 5)
	}
	// Do not advertise content slots beyond the total capacity of equipped
	// utility bags. Empty unlocked bag positions contribute no storage.
	if normalCapacity < 0 {
		normalCapacity = 0
	}
	// MX storage retains its existing unlock-based capacity model; utility
	// bags in the normal bag positions do not alter the separate MX storage.
	mxCapacity = 12
	slotCapacity := []int{6, 6, 12, 12, 12}
	for i := 0; i < mxCount && i < len(slotCapacity); i++ {
		mxCapacity += slotCapacity[i]
	}

	return map[string]interface{}{
		"tempList":    tempList,
		"tempBag":     tempBag,
		"tempSlotNum": normalCapacity,
		"tempbagNum":  normalCount,
		"curNum":      normalItemCount,
		"ot":          0,
		"dire":        0,
		"mx": map[string]interface{}{
			"tempSlotNum": mxCapacity,
			"tempbagNum":  mxCount,
			"curNum":      mxItemCount,
			"tempBag":     mxTempBag,
			"tempList":    mxTempList,
		},
	}
}
