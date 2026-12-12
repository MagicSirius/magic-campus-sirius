package auth

import "context"

type RuneRecovery interface {
	RecoverDuplicateRunes(context.Context, int64) (int, error)
}

func (h *Handler) SetRuneRecovery(r RuneRecovery) {
	h.runeRecovery = r
}
