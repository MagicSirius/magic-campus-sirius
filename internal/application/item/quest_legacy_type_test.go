package item

import (
 "testing"
 domainitem "github.com/luthebao/mcgame/internal/domain/item"
)

func TestQuestLegacyItemTableMatching(t *testing.T) {
 it := &domainitem.Item{TemplateID: 1407, ItemType: domainitem.ItemType(5)}
 if !itemMatchesTableType(it, 29) || itemMatchesTableType(it, 19) {
  t.Fatal("legacy non-equipment item must match item template only")
 }
}
