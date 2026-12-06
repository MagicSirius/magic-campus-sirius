package npc

import (
    "context"
    "fmt"
    "go.uber.org/zap"

    domainitem "mcgame-server/internal/domain/item"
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

func (h *Handler) handleSecretTreasureHuntNPCAction(ctx *rtmp.RPCContext, characterID int64, funcID string) (bool, error) {
    message, handled := secretTreasureHuntNPCMessage(funcID)
    if !handled {
        return false, nil
    }
    if ctx == nil || ctx.Connection == nil {
        return true, nil
    }

    switch funcID {
    case "receive_ranking_reward", "receive_speed_ranking_reward":
        if h.statFeatureRepo == nil || h.itemService == nil {
            message = "O serviço de resgate está indisponível no momento. Tente novamente mais tarde."
            break
        }
        rankingType := "score"
        if funcID == "receive_speed_ranking_reward" {
            rankingType = "speed"
        }
        var grantedItem *domainitem.Item
        result, err := h.statFeatureRepo.RedeemSecretTreasureHuntReward(
            ctx.Context,
            characterID,
            rankingType,
            func(txCtx context.Context, charID int64, packageID int) error {
                if h.gameData == nil || h.gameData.GetItem(packageID) == nil {
                    return fmt.Errorf("Secret Treasure Hunt reward package %d has no loaded item template", packageID)
                }
                added, grantErr := h.itemService.AddItemToSlot(
                    txCtx, charID, packageID,
                    domainitem.ItemTypeConsumable, 1, false, domainitem.SlotTypeBag,
                )
                if grantErr == nil {
                    grantedItem = added
                }
                return grantErr
            },
        )
        if err != nil {
            h.logger.Warn("Secret Treasure Hunt reward redemption rejected",
                zap.Int64("character_id", characterID),
                zap.String("ranking_type", rankingType),
                zap.Error(err),
            )
            message = "Não foi possível confirmar sua premiação. Verifique se existe uma classificação final e tente novamente mais tarde."
            break
        }
        if result.AlreadyClaimed {
            message = "Esta premiação já foi resgatada anteriormente."
        } else if result.Granted {
            message = fmt.Sprintf("Premiação do ranking recebida! Sua posição: %d. O pacote %d foi enviado à sua bolsa.", result.Rank, result.PackageID)
            if grantedItem != nil {
                itemName := ""
                itemKind := 0
                if h.gameData != nil {
                    if template := h.gameData.GetItem(result.PackageID); template != nil {
                        itemName = template.Name
                        itemKind = int(template.Kind)
                    }
                }
                _ = ctx.Connection.SendCallback("onAddItem", map[string]interface{}{
                    "i": result.PackageID, "q": 1, "s": "", "c": grantedItem.ColorCode,
                    "t": 28, "n": itemName, "tt": itemKind,
                })
                _ = ctx.Connection.SendCallback("onAddCharactorSlot", grantedItem.ToDTO())
            }
        } else {
            message = "Não foi possível confirmar sua elegibilidade para esta premiação."
        }
    }

    if err := ctx.Connection.SendCallback("onNpcMsg", secretTreasureHuntNPCID, message); err != nil {
        return true, err
    }
    return true, nil
}

