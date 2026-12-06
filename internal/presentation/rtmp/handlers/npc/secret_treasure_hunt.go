package npc

import (
    "mcgame-server/internal/infrastructure/rtmp"
)

const secretTreasureHuntNPCID = 2351

// secretTreasureHuntNPCMessage deliberately keeps event entry and claims closed
// until the server has an authoritative active period/finalized ranking and an
// atomic inventory-delivery implementation. The guide only describes verified
// package contents; it does not promise an unverified event schedule.
func secretTreasureHuntNPCMessage(funcID string) (string, bool) {
    switch funcID {
    case "enter_secret_realm":
        return "A entrada no Reino Secreto ainda não está habilitada. Aguarde a ativação oficial do evento.", true
    case "receive_ranking_reward":
        return "O resgate do ranking de pontos ainda não está habilitado. As recompensas só poderão ser retiradas após a publicação de uma classificação final válida.", true
    case "receive_speed_ranking_reward":
        return "O resgate do ranking de velocidade ainda não está habilitado. As recompensas só poderão ser retiradas após a publicação de uma classificação final válida.", true
    case "secret_realm_guide":
        return "Exploração do Reino Secreto — existem duas classificações independentes: pontuação e velocidade. Em cada uma, os pacotes de premiação correspondem ao 1º, 2º, 3º lugar e Top 10. Os pacotes 5290–5293 pertencem ao ranking de pontos; 5294–5297 ao ranking de velocidade.\n\n1º lugar: 200 Cristais da Alma Real, 35 Pedras de Contrato, 35 Cristais Mágicos do Caos, 35 Poeiras Infinitas e 5 Cristais do Reino Divino.\n2º lugar: 200, 30, 30, 30 e 3, respectivamente.\n3º lugar: 100, 25, 25, 25 e 2.\nTop 10: 100, 20, 20 e 20; sem Cristal do Reino Divino.\n\nA entrada e os resgates permanecem temporariamente indisponíveis enquanto o servidor conclui a recuperação das regras e da entrega segura das premiações.", true
    default:
        return "", false
    }
}

func (h *Handler) handleSecretTreasureHuntNPCAction(ctx *rtmp.RPCContext, funcID string) (bool, error) {
    message, handled := secretTreasureHuntNPCMessage(funcID)
    if !handled {
        return false, nil
    }
    if ctx == nil || ctx.Connection == nil {
        return true, nil
    }
    if err := ctx.Connection.SendCallback("onNpcMsg", secretTreasureHuntNPCID, message); err != nil {
        return true, err
    }
    return true, nil
}

