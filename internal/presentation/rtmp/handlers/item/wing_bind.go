package item

import (
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
)

// ChangeWingBind is the wing-panel entry point. It reuses the existing
// preview/confirm flow while ChangeBind applies the wing-specific catalog
// contract: 30,000 silver and 10 units of item 2843.
func (h *Handler) ChangeWingBind(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 2 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	return h.ChangeBind(ctx, []interface{}{args[0], args[1], false})
}
