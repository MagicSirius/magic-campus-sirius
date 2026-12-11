// Open-sourced by BaoLT

// Rune panel RPC handler.
// Inbound: getRuneBagData, exchangeRune, runeMove, arrangeRuneBag.
// Outbound: updateRuneChipBag (push after chip-bag mutations),
// onRuneBagUpdate (push of the full runeInfo after a bag move/arrange).
package rune

import (
	"context"
	apprune "mcgame-server/internal/application/rune"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type PetPropertyProvider interface {
	PRSPropertySnapshots(ctx context.Context, charID int64) ([]map[string]interface{}, error)
}

type CharacterPropertyProvider interface {
	GetByID(ctx context.Context, characterID int64) (*character.Character, error)
	BuildViewPropertiesWithEquipment(char *character.Character, bonuses character.EquipmentStatBonuses) map[string]interface{}
}

type EquipmentPropertyProvider interface {
	AggregateEquipmentStats(ctx context.Context, charID int64) character.EquipmentStatBonuses
}

type Handler struct {
	characterProvider   CharacterPropertyProvider
	equipmentProvider   EquipmentPropertyProvider
	petPropertyProvider PetPropertyProvider
	logger              *zap.Logger
	service             *apprune.Service
}

func NewHandler(service *apprune.Service, logger *zap.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("getRuneBagData", h.GetRuneBagData)
	dispatcher.Register("exchangeRune", h.ExchangeRune)
	dispatcher.Register("runeMove", h.RuneMove)
	dispatcher.Register("arrangeRuneBag", h.ArrangeRuneBag)
	dispatcher.Register("runeSet", h.RuneSet)
	dispatcher.Register("runeRemove", h.RuneRemove)
	dispatcher.Register("runeUpLvl", h.RuneUpLvl)
	dispatcher.Register("runeResolve", h.RuneResolve)
}

func (h *Handler) SetPetPropertyProvider(provider PetPropertyProvider) {
	h.petPropertyProvider = provider
}

func (h *Handler) refreshPetProperties(ctx context.Context, conn *rtmp.Connection, charID int64) {
	if h.petPropertyProvider == nil || conn == nil {
		return
	}

	snapshots, err := h.petPropertyProvider.PRSPropertySnapshots(ctx, charID)
	if err != nil {
		h.logger.Warn("rune: refresh pet properties failed", zap.Error(err))
		return
	}

	for _, snapshot := range snapshots {
		conn.SendCallback("onRefreshPetProp", snapshot)
	}
}

func (h *Handler) SetCharacterPropertyProviders(
	chars CharacterPropertyProvider,
	equipment EquipmentPropertyProvider,
) {
	h.characterProvider = chars
	h.equipmentProvider = equipment
}

func (h *Handler) refreshCharacterProperties(
	ctx context.Context,
	conn *rtmp.Connection,
	charID int64,
) {
	if conn == nil || h.characterProvider == nil || h.equipmentProvider == nil {
		return
	}

	ch, err := h.characterProvider.GetByID(ctx, charID)
	if err != nil || ch == nil {
		return
	}

	bonuses := h.equipmentProvider.AggregateEquipmentStats(ctx, charID)
	props := h.characterProvider.BuildViewPropertiesWithEquipment(ch, bonuses)

	if err := conn.SendCallback("onUPP", map[string]interface{}{
		"property": props,
	}); err != nil {
		h.logger.Warn("rune: refresh character properties failed", zap.Error(err))
	}
}
