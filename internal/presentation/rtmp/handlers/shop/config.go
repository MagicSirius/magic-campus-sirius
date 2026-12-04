// Open-sourced by BaoLT

// Shop config handlers and currency helpers.
package shop

import (
	"fmt"
	"strings"

	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func getCurrencyName(currencyType int) string {
	switch currencyType {
	case 1:
		return "Bạc khóa"
	case 2:
		return "Bạc"
	case 3:
		return "Vàng khóa"
	case 4:
		return "Vàng"
	case 7:
		return "Huy chương Liên Minh"
	case 10:
		return "Điểm Năm Mới"
	case 11:
		return "Điểm Tết"
	case 12:
		return "Điểm Valentine"
	case 13:
		return "Điểm Lồng Đèn"
	case 14:
		return "Điểm Quốc Tế Lao Động"
	case 15:
		return "Điểm Câu Cá"
	case 16:
		return "Điểm Thất Tịch"
	case 17:
		return "Điểm Mùa Hè"
	case 18:
		return "Điểm Kỷ Niệm"
	case 19:
		return "Điểm Đấu Trường Thú"
	case 20:
		return "Cống hiến Bang Hội (Thường)"
	case 21:
		return "Cống hiến Bang Hội (Quyên góp)"
	case 22:
		return "Điểm Giáng Sinh"
	case 25:
		return "Điểm Quốc Khánh"
	case 26:
		return "Mảnh Thú Cưỡi"
	case 29:
		return "Điểm World Cup"
	case 30:
		return "Vàng World Cup"
	case 31:
		return "Điểm Olympic"
	case 49:
		return "Điểm Chu Niên"
	case 58:
		return "Điểm Ngày Độc Thân"
	case 60:
		return "Điểm ShowTime"
	case 61:
		return "Vàng Shop"
	case 62:
		return "Điểm Tiêu Hao Chu Niên"
	case 64:
		return "MC Beans"
	case 65:
		return "Điểm Hoạt Động Đấu Trường Thú"
	case 69:
		return "Điểm ShowTime 2"
	case 223:
		return "Điểm đổi thưởng (Epoint)"
	default:
		return "Điểm"
	}
}

func getCurrencyKey(currencyType int) string {
	switch currencyType {
	case 1:
		return "moneyBind"
	case 2:
		return "money"
	case 3:
		return "goldBind"
	case 4:
		return "gold"
	case 20:
		return "guildContrib"
	case 61:
		return "shopGold"
	case 64:
		return "mcbeans"
	case 223:
		return "exPoint"
	case 0:
		return "honor"
	default:
		return "money"
	}
}

// flashShopSlotUpdate serializes a slot using the exact string format consumed
// by CallBackGlobal.parseAndSetShopSlot in the original Flash client.
func flashShopSlotUpdate(slot map[string]interface{}) string {
	keys := []string{
		"id", "amount", "gold", "gt", "itemId", "money",
		"pNum1", "pNum2", "pType1", "pType2", "point",
		"position", "priceAll", "quality", "r", "sale",
		"sid", "st", "type", "currentAmount", "shopType",
	}
	id := fmt.Sprint(slot["id"])
	parts := make([]string, 0, len(keys)+1)
	parts = append(parts, id)
	for _, key := range keys {
		if value, ok := slot[key]; ok {
			parts = append(parts, fmt.Sprintf("obj.%s='%v'", key, value))
		}
	}
	return strings.Join(parts, ";")
}

func flashShopSlotUpdates(slots []map[string]interface{}) []string {
	updates := make([]string, 0, len(slots))
	for _, slot := range slots {
		if slot != nil {
			updates = append(updates, flashShopSlotUpdate(slot))
		}
	}
	return updates
}

const fullShopCatalogCallbackBatchSize = 100

// splitShopSlotUpdates keeps each AMF callback small enough for the legacy
// Flash client and RTMP transport while preserving the original slot order.
func splitShopSlotUpdates(updates []string, batchSize int) [][]string {
	if batchSize <= 0 {
		batchSize = fullShopCatalogCallbackBatchSize
	}
	if len(updates) == 0 {
		return [][]string{{}}
	}
	batches := make([][]string, 0, (len(updates)+batchSize-1)/batchSize)
	for start := 0; start < len(updates); start += batchSize {
		end := start + batchSize
		if end > len(updates) {
			end = len(updates)
		}
		batches = append(batches, updates[start:end])
	}
	return batches
}

func sendFullShopCatalogCallbacks(conn *rtmp.Connection, updates []string) error {
	for _, batch := range splitShopSlotUpdates(updates, fullShopCatalogCallbackBatchSize) {
		if err := conn.SendCallback("onGetShopConfig", []interface{}{0, "", batch}); err != nil {
			return err
		}
	}
	return nil
}

func isFullShopCatalogRequest(args []interface{}) bool {
	return len(args) == 0 || (len(args) == 1 && args[0] == nil)
}

func (h *Handler) GetShopConfig(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if isFullShopCatalogRequest(args) {
		slots, err := h.shopService.GetAllShopSlots(ctx.Context)
		if err != nil {
			h.logger.Error("GetShopConfig: failed to load full Shop catalog", zap.Error(err))
			result := []interface{}{1, err.Error(), []string{}}
			_ = ctx.Connection.SendCallback("onGetShopConfig", result)
			// This RPC is callback-driven in the original Flash protocol.
			// Returning result as well sends a second AMF RPC response that
			// the client does not expect; acknowledge only through callback.
			return nil, nil
		}
		updates := flashShopSlotUpdates(slots)
		if err := sendFullShopCatalogCallbacks(ctx.Connection, updates); err != nil {
			h.logger.Error("Failed to send full onGetShopConfig catalog batch", zap.Uint32("conn_id", ctx.ConnID), zap.Int("slot_count", len(slots)), zap.Error(err))
			return nil, nil
		}
		h.logger.Info("GetShopConfig: full Shop catalog sent in bounded callbacks",
			zap.Uint32("conn_id", ctx.ConnID),
			zap.Int("slot_count", len(slots)),
			zap.Int("callback_count", len(splitShopSlotUpdates(updates, fullShopCatalogCallbackBatchSize))))
		return nil, nil
	}
	shopID := 0
	switch value := args[0].(type) {
	case float64:
		shopID = int(value)
	case int:
		shopID = value
	case int32:
		shopID = int(value)
	case int64:
		shopID = int(value)
	}
	if shopID <= 0 {
		return nil, nil
	}

	config, err := h.shopService.GetShopConfig(ctx.Context, shopID)
	if err != nil {
		h.logger.Warn("GetShopConfig failed", zap.Int("shop_id", shopID), zap.Error(err))
		return nil, nil
	}
	result := []interface{}{config.ShopID, config.Name, flashShopSlotUpdates(config.Slots)}
	if err := ctx.Connection.SendCallback("onGetShopConfig", result); err != nil {
		h.logger.Error("Failed to send onGetShopConfig callback", zap.Uint32("conn_id", ctx.ConnID), zap.Error(err))
	}
	return nil, nil
}

func (h *Handler) GetLimitShopConfig(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	slots, err := h.shopService.GetLimitShopSlots(ctx.Context)
	if err != nil {
		h.logger.Warn("GetLimitShopConfig failed", zap.Error(err))
		result := []interface{}{1, err.Error(), []string{}}
		_ = ctx.Connection.SendCallback("onGetLimitShopConfig", result)
		return nil, nil
	}
	result := []interface{}{0, "", flashShopSlotUpdates(slots)}
	if err := ctx.Connection.SendCallback("onGetLimitShopConfig", result); err != nil {
		h.logger.Error("Failed to send onGetLimitShopConfig callback", zap.Uint32("conn_id", ctx.ConnID), zap.Error(err))
	}
	return nil, nil
}

func (h *Handler) GetRemainShopConfig(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	// The original Flash callback currently only validates the status tuple;
	// it does not consume any remaining-stock payload. Keep the protocol ACK
	// explicit until a server-side stock source is introduced.
	result := []interface{}{0, "", []interface{}{}}
	if err := ctx.Connection.SendCallback("onGetRemainShopConfig", result); err != nil {
		h.logger.Error("Failed to send onGetRemainShopConfig callback", zap.Uint32("conn_id", ctx.ConnID), zap.Error(err))
	}
	return nil, nil
}
