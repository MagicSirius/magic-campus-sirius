// Open-sourced by BaoLT

// Combat NPC click handlers.
package npc

import (
	"fmt"
	"strconv"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/creature"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) NpcFuncClick(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	var npcID int
	var passHash string
	foundID := false

	for _, arg := range args {
		if arg == nil {
			continue
		}
		if !foundID {
			switch v := arg.(type) {
			case float64:
				npcID = int(v)
				foundID = true
			case int:
				npcID = v
				foundID = true
			case string:
				if id, err := strconv.Atoi(v); err == nil && id > 0 {
					npcID = id
					foundID = true
				}
			}
		} else if s, ok := arg.(string); ok {
			passHash = s
			break
		}
	}

	if npcID == 0 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	if legendQuestBattleID(npcID) != 0 {
		characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
		if err != nil {
			return nil, pkgerrors.ErrUnauthorized
		}
		if handled, response, err := h.tryHandleQuestBattleNPCClick(ctx, characterID, npcID); handled || err != nil {
			return response, err
		}
	}

	if h.gameData != nil {
		npc := h.gameData.GetNPC(npcID)
		if npc != nil {
			// The original client routes NPCs with a positive type through npcFuncClick.
			// These two NPCs are the world entrance and the in-dungeon gate for
			// Liệt Diễm Thâm Uyên; without an explicit callback the click silently
			// falls through and the player never receives an entry option.
			if npcID == 200 || npcID == 1559 {
				options := []map[string]interface{}{
					{"label": "Fácil", "func": fmt.Sprintf("abyss_dungeon_enter_%d_1", npcID)},
					{"label": "Normal", "func": fmt.Sprintf("abyss_dungeon_enter_%d_2", npcID)},
					{"label": "Pesadelo", "func": fmt.Sprintf("abyss_dungeon_enter_%d_3", npcID)},
					{"label": "Como Participar?", "func": fmt.Sprintf("abyss_dungeon_guide_%d", npcID)},
				}
				if err := ctx.Connection.SendCallbackSync("onList", npcID, "Labirinto das Chamas do Abismo", "Escolha a dificuldade. O líder inicia a exploração; todos os participantes ativos precisam estar no nível 90 ou superior.", options); err != nil {
					h.logger.Error("Failed to open abyss dungeon NPC menu", zap.Int("npc_id", npcID), zap.Error(err))
				}
				return nil, nil
			}

			if npc.ShopID > 0 {
				shopID := int(npc.ShopID)
				h.logger.Info("NpcFuncClick opening shop", zap.Int("npc_id", npcID), zap.Int("shop_id", shopID))

				if err := sendDirectNPCShop(ctx, shopID); err != nil {
					h.logger.Warn("Failed to send direct npc shop callback", zap.Error(err))
				}
				return nil, nil
			}

			switch creature.NPCType(npc.Type) {
			case creature.NPCTypeBank:
				h.logger.Info("NpcFuncClick: opening Bank panel", zap.Int("npc_id", npcID))

				if passHash == "" {
					ctx.Connection.SendCallback("onNpcMsg", npcID, "Digite a senha do baú!")
					return nil, nil
				}

				if err := rtmputils.VerifySecondaryPassword(ctx.Context, h.accountRepo, ctx.AccountID, passHash); err != nil {
					h.logger.Warn("NpcFuncClick: incorrect bank password", zap.String("accountID", ctx.AccountID), zap.Error(err))
					ctx.Connection.SendCallback("onNpcMsg", npcID, "A senha do baú está incorreta!")
					return nil, nil
				}

				if err := rtmputils.CacheSecondaryPassword(ctx.Connection, passHash); err != nil {
					h.logger.Error("NpcFuncClick: failed to sync client password", zap.Error(err))
				}

				if err := ctx.Connection.SendCallback("initViewBankPanel"); err != nil {
					h.logger.Error("Failed to send initViewBankPanel", zap.Error(err))
				}
				return nil, nil
			case creature.NPCTypeAuction:
				h.logger.Info("NpcFuncClick: opening Auction panel", zap.Int("npc_id", npcID))
				data := map[string]interface{}{
					"flag":          true,
					"npcId":         npcID,
					"myAuctionList": map[string]interface{}{},
				}
				if err := ctx.Connection.SendCallback("onInitViewAuctionP", data); err != nil {
					h.logger.Error("Failed to send onInitViewAuctionP", zap.Error(err))
				}
				return nil, nil
			case creature.NPCTypeCallboard:
				h.logger.Info("NpcFuncClick: CallBoard clicked", zap.Int("npc_id", npcID))
			}
		}
	}

	h.logger.Warn("NpcFuncClick called for NPC without shop or not found", zap.Int("npc_id", npcID))
	return nil, nil
}

func (h *Handler) ClickNpc(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	var npcID int
	switch v := args[0].(type) {
	case float64:
		npcID = int(v)
	case int:
		npcID = v
	case string:
		id, err := strconv.Atoi(v)
		if err != nil || id <= 0 {
			return nil, pkgerrors.ErrInvalidArgs
		}
		npcID = id
	default:
		return nil, pkgerrors.ErrInvalidArgs
	}

	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	if handled, err := h.tryHandleFarmNPCClick(ctx, characterID, npcID); handled || err != nil {
		return nil, err
	}
	if handled, response, err := h.tryHandleQuestBattleNPCClick(ctx, characterID, npcID); handled || err != nil {
		return response, err
	}
	if handled, err := h.tryHandleFishingNPCClick(ctx, characterID, npcID); handled || err != nil {
		return nil, err
	}
	if handled, err := h.tryHandleProductNPCClick(ctx, characterID, npcID); handled || err != nil {
		return nil, err
	}
	if handled, err := h.tryHandleHerbNPCClick(ctx, characterID, npcID); handled || err != nil {
		return nil, err
	}
	if handled, err := h.tryHandleGuildBuildingNPCClick(ctx, npcID); handled || err != nil {
		return nil, err
	}

	if npcID == 1287 {
		oldRoomID, _ := ctx.Connection.GetSceneInfo()
		channelID := ctx.Connection.GetChannelID()
		safeX, safeY := h.sceneService.GetSafePoint(3)

		if oldRoomID != 0 && oldRoomID != 3 {
			h.sceneManager.BroadcastToConnectionScene(ctx.Connection, channelID, oldRoomID, ctx.ConnID, "onCharLeaveScene", characterID)
			ctx.Connection.SetSceneInfo(3, characterID)
			h.sceneManager.MoveToScene(channelID, oldRoomID, 3, ctx.Connection)
		} else if oldRoomID == 0 {
			ctx.Connection.SetSceneInfo(3, characterID)
			h.sceneManager.AddToScene(channelID, 3, ctx.Connection)
		}

		if err := h.charService.UpdatePosition(ctx.Context, characterID, character.Position{MapID: 3, X: safeX, Y: safeY}); err != nil {
			return rtmp.ErrorToResponse(err), nil
		}
		if err := h.sendSceneResetCallbacks(ctx.Connection); err != nil {
			h.logger.Error("Failed to send scene reset callbacks", zap.Error(err))
		}
		if err := ctx.Connection.SendCallback("onSceneEnter", 3, safeX, safeY, -1); err != nil {
			h.logger.Error("Failed to send onSceneEnter callback", zap.Error(err))
		}

		if oldRoomID != 0 && oldRoomID != 3 {
			char, err := h.charService.GetByID(ctx.Context, characterID)
			if err == nil {
				char.MapID = 3
				char.PosX = safeX
				char.PosY = safeY
				playerData := h.sceneService.GetCharacterForClient(char)
				h.sceneManager.BroadcastToConnectionScene(ctx.Connection, channelID, 3, ctx.ConnID, "onScenePlayerEntered", playerData)
			}
		}
		return nil, nil
	}

	if npcID == 434 {
		npcName := "Treinamento Espiritual"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "O que deseja fazer?"
		options := []map[string]interface{}{
			{"label": "Missões e recuperação", "func": npcInteractionFuncID(npcID)},
			{"label": "Treinamento automático", "func": "auto_cultivation"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 211 {
		npcName := "Campo de Batalha das Guildas"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "A Guerra de Guildas é onde as guildas demonstram sua força. Participe e conquiste recompensas especiais!"
		options := []map[string]interface{}{
			{"label": "Inscrever-se para a batalha", "func": "gwc_register"},
			{"label": "Ver equipes", "func": "gwc_view_team"},
			{"label": "Entrar no mapa da Guerra de Guildas", "func": "gwc_enter_map"},
			{"label": "Recompensa individual da Guerra de Guildas (guilda derrotada)", "func": "gwc_reward_personal_loss"},
			{"label": "Recompensa do ranking mensal da Guerra de Guildas", "func": "gwc_reward_ranking_month"},
			{"label": "Ver inscrições da Guerra de Guildas", "func": "gwc_view_registration"},
			{"label": "Ver regras", "func": "gwc_view_rules"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 949 {
		hasGuild, err := h.hasGuildMembership(ctx.Context, characterID)
		if err != nil {
			return nil, err
		}
		if !hasGuild {
			ctx.Connection.SendCallback("a", "Você ainda não entrou em uma guilda.")
			return nil, nil
		}
		if err := h.teleportToPosition(ctx, characterID, 49, 1800, 1360); err != nil {
			return nil, err
		}
		return nil, nil
	}

	if npcID == 186 {
		npcName := "Recompensas de Atividade"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Qual recompensa deseja receber?"
		options := []map[string]interface{}{
			{"label": "Receber bônus x2 de Cultivo Espiritual", "func": "receive_x2_spirit"},
			{"label": "Receber experiência em dobro", "func": "receive_double_exp"},
			{"label": "Trocar Certificado do Deus da Guerra", "func": "exchange_war_god_token"},
			{"label": "Receber Sangue Demoníaco Linglong", "func": "receive_ma_huyet"},
			{"label": "Ver total de pontos de atividade", "func": "view_activity_points"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 2351 {
		npcName := "Exploração do Reino Secreto"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "O que deseja fazer?"
		options := []map[string]interface{}{
			{"label": "Entrar no Reino Secreto", "func": "enter_secret_realm"},
			{"label": "Resgatar recompensa do ranking de pontos", "func": "receive_ranking_reward"},
			{"label": "Resgatar recompensa do ranking de velocidade", "func": "receive_speed_ranking_reward"},
			{"label": "Instruções", "func": "secret_realm_guide"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 2071 {
		npcName := "Sala de Espera"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "O que deseja fazer?"
		options := []map[string]interface{}{
			{"label": "Entrar na sala de espera 1", "func": "enter_waiting_room_1"},
			{"label": "Entrar na sala de espera 2", "func": "enter_waiting_room_2"},
			{"label": "Entrar na sala de espera 3", "func": "enter_waiting_room_3"},
			{"label": "Resgatar recompensa do ranking", "func": "receive_room_ranking_reward"},
			{"label": "Instruções", "func": "waiting_room_guide"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 47 {
		npcName := "Inscrição"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "O que deseja fazer?"
		options := []map[string]interface{}{
			{"label": "Quero me inscrever", "func": "register_activity"},
			{"label": "Conhecer as regras", "func": "view_rules"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 489 {
		ctx.Connection.SendCallback("onNpcMsg", 489, "Não há missões de família disponíveis para você aqui.")
		return nil, nil
	}

	if npcID == 1153 {
		npcName := "Desafio da Família"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "O que deseja fazer?"
		options := []map[string]interface{}{
			{"label": "Por favor, me ensine", "func": "clan_training_ask"},
			{"label": "Preciso me preparar primeiro", "func": "close_dialog"},
			{"label": "Ver batalha", "func": "view_battle"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 1637 {
		npcName := "Fadinha"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "As Fadinhas não apenas ajudam seus mestres com seu poder, mas também são companheiras ideais."
		options := []map[string]interface{}{
			{"label": "Adotar Fadinha gratuitamente (Anjo)", "func": "adopt_free_fairy"},
			{"label": "Comprar outra Fadinha", "func": "buy_other_fairy"},
			{"label": "Conhecer as Fadinhas", "func": "fairy_info"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID >= 1681 && npcID <= 1686 {
		ctx.Connection.SendCallback("onSystemSay", "Você ainda não aceitou uma missão.")
		return nil, nil
	}

	if npcID == 1666 {
		npcName := "Poção de Potencial"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Jogadores de nível 140 ou superior podem trocar por Poções de Potencial para aumentar os pontos de atributos do personagem."
		options := []map[string]interface{}{
			{"label": "Obter e usar Poção de Potencial", "func": "potential_drug_use"},
			{"label": "O que é a Poção de Potencial?", "func": "potential_drug_info"},
			{"label": "Quantas poções você já trocou?", "func": "potential_drug_count"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 1572 {
		npcName := "Competição de Pesca"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Bem-vindos à Competição de Pesca! Os vencedores recebem títulos valiosos e recompensas especiais!\n\n<font color=\"#FF0000\">Horário: todos os domingos, das 14h às 15h</font>"
		options := []map[string]interface{}{
			{"label": "Entrar na área da competição", "func": "fishing_enter"},
			{"label": "Regras da competição", "func": "fishing_rules"},
			{"label": "Ver classificação", "func": "fishing_ranking"},
			{"label": "Resgatar recompensa pendente", "func": "fishing_reward"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 1860 {
		npcName := "Sacerdote de Pangbei"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Este lugar já foi um campo de batalha feroz. Somente guerreiros talentosos podem se tornar verdadeiros herdeiros."
		options := []map[string]interface{}{
			{"label": "Obter título", "func": "battlefield_get_title"},
			{"label": "Ver total de recompensas", "func": "battlefield_view_rewards"},
			{"label": "Recompensa adicional", "func": "battlefield_extra_reward"},
			{"label": "Guerreiros do campo de batalha", "func": "battlefield_guide"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 1502 {
		npcName := "NPC 1502"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Deseja mudar sua aparência? Transformar-se em um dos mascotes adoráveis de Magic Campus ou deixar suas asas únicas? Posso ajudar!"
		options := []map[string]interface{}{
			{"label": "Quero tingir meu personagem", "func": "dye_self"},
			{"label": "Quero tingir minhas asas", "func": "dye_wings_orange"},
			{"label": "Asas Douradas do Deus da Guerra", "func": "dye_wings_war_god"},
			{"label": "Mudar para asas de Pavão", "func": "change_wing_peacock"},
			{"label": "Tingir asas (efeito válido por 21 dias)", "func": "dye_wings_timed"},
			{"label": "Mudar aparência do personagem", "func": "change_char_shape"},
			{"label": "Aprender sobre tingimento", "func": "dye_how_to"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 1700 {
		npcName := "Senhor da Cidade de Dongxuan"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Posso levá-lo ao Palácio Astral para desafiar seu Guardião (recomendamos formar um grupo)."
		options := []map[string]interface{}{
			{"label": "Entrar nos Doze Palácios Astrais", "func": "enter_zodiac_palace"},
			{"label": "Conhecer os Doze Palácios Astrais", "func": "zodiac_info"},
			{"label": "Instruções para trocar o título astral.", "func": "zodiac_title_guide"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 938 {
		npcName := "Mercador Taotie"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "O Continente Wuyou está sendo invadido novamente! O chefe Hydra está liderando suas tropas no Canal 3 da Terra das Nuvens. Guerreiros, corram para selá-lo!"
		options := []map[string]interface{}{
			{"label": "Recompensa adicional", "func": "boss_extra_reward"},
			{"label": "Evento do Chefe Mundial", "func": "boss_world_info"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 937 {
		npcName := "NPC 937"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Meu irmão e eu temos a missão de proteger esta cidade. Há armadilhas perigosas por toda parte. Tenha cuidado para não se perder! Você pode trocar seus pontos excedentes de Cultivo Espiritual."
		options := []map[string]interface{}{
			{"label": "Ver missões", "func": "view_quest_937"},
			{"label": "Trocar 250", "func": "exchange_250"},
			{"label": "Trocar 25", "func": "exchange_25"},
			{"label": "Ver pontos de Cultivo Espiritual", "func": "view_spirit_points"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 929 {
		npcName := "NPC 929"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Boas-vindas, viajante! Esta é a bela Cidade de Quangu."
		options := []map[string]interface{}{
			{"label": "Missões e Cultivo Espiritual", "func": "quest_spirit_929"},
			{"label": "Cultivo Espiritual automático", "func": "auto_spirit_929"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 2309 {
		npcName := "NPC 2309"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := `Atenção:
1. Cada jogador possui seu próprio histórico de andares concluídos.
2. O progresso do grupo será determinado pelo menor andar concluído entre seus membros.
3. No Corredor Infinito, você pode formar grupos livremente e desafiar o chefe para avançar ao próximo andar, conforme o menor progresso do grupo.
4. A primeira conclusão de cada andar concede uma recompensa, resgatável uma vez por dia.`

		options := []map[string]interface{}{
			{"label": `Entrar no Corredor Infinito — Início`, "func": "hlvt_start"},
			{"label": "Ir para: progresso anterior (andar 12)", "func": "hlvt_prev_progress"},
			{"label": "Ver andar máximo disponível", "func": "hlvt_max_possible"},
			{"label": "Ver andar mais alto concluído", "func": "hlvt_max_cleared"},
			{"label": "Resgatar recompensa diária", "func": "hlvt_daily_reward"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID >= 2310 && npcID <= 2317 {
		npcName := "NPC"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Não há pistas. Volte à Cidade de Dongxuan e converse com o capitão."
		options := []map[string]interface{}{
			{"label": "Ir para a Cidade de Dongxuan", "func": "hlvt_goto_dong_huyen"},
			{"label": "Ir para a Cidade de Quangu", "func": "hlvt_goto_quyen_co"},
			{"label": "Ainda falta mais um andar!", "func": "hlvt_one_floor_left"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID >= 2301 && npcID <= 2308 {
		npcName := "NPC"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Atenção: não confie apenas no que vê.\nNo grupo, os monstros enfrentados são\ndeterminados pelo menor andar concluído\nentre os integrantes! Antes da batalha,\nvocê pode consultar os chefes de cada andar."

		options := []map[string]interface{}{
			{"label": "Venha cá! Vou expulsá-lo daqui.", "func": fmt.Sprintf("hlvt_kick_out_%d", npcID)},
			{"label": "Diga-me quem estou enfrentando.", "func": fmt.Sprintf("hlvt_boss_current_%d", npcID)},
			{"label": "Quero continuar.", "func": fmt.Sprintf("hlvt_continue_%d", npcID)},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID >= 2293 && npcID <= 2300 {
		npcName := "NPC"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		floorNum := npcID - 2291
		if npcID == 2300 {
			floorNum = 10
		}

		content := "Este lugar não tem fim. Será que nunca conseguiremos escapar? Deve haver aqui um símbolo que ninguém encontrou..."

		options := []map[string]interface{}{
			{"label": fmt.Sprintf("Ir para: próximo andar do Corredor Infinito (andar %d)", floorNum), "func": fmt.Sprintf("hlvt_next_floor_%d", npcID)},
			{"label": "Quero explorar mais um andar", "func": fmt.Sprintf("hlvt_explore_more_%d", npcID)},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 1227 {
		npcName := "NPC 1227"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "O trabalho no campo é árduo, mas seus frutos são generosos. Trabalho nesta atividade há mais de 22 anos. Para qual fazenda deseja ir?"
		options := []map[string]interface{}{
			{"label": "Fazenda 1", "func": fmt.Sprintf("farm_map_1_%d", npcID)},
			{"label": "Fazenda 2", "func": fmt.Sprintf("farm_map_2_%d", npcID)},
			{"label": "Ver missões", "func": fmt.Sprintf("farm_quests_%d", npcID)},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if (npcID >= 1707 && npcID <= 1725) || npcID == 1228 {
		npcName := "NPC"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "O plantio permite colher diversos produtos! Há cultivos de curta duração, que amadurecem em 5 minutos, e de longa duração, que amadurecem em 40 minutos e rendem bastante. Qual deseja plantar?"
		options := []map[string]interface{}{
			{"label": "Plantar cultivo de curta duração", "func": fmt.Sprintf("plant_short_term_%d", npcID)},
			{"label": "Plantar cultivo de longa duração", "func": fmt.Sprintf("plant_long_term_%d", npcID)},
			{"label": "Plantar cultivo especial", "func": fmt.Sprintf("plant_special_%d", npcID)},
			{"label": "Ações da fazenda", "func": fmt.Sprintf("farm_operation_%d", npcID)},
			{"label": "Quero ver como plantar", "func": "view_planting_guide"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 1776 {
		npcName := "NPC 1776"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "O Rei Demônio ameaça invadir o Continente Wuyou. Guerreiros de nível 120 ou superior, preparem-se para expulsar essas criaturas!"
		options := []map[string]interface{}{
			{"label": "Entrar no Templo dos Demônios", "func": fmt.Sprintf("chu_ma_dien_enter_%d", npcID)},
			{"label": "Templo dos Demônios", "func": fmt.Sprintf("chu_ma_dien_guide_%d", npcID)},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 421 {
		npcName := "NPC 421"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "O Festival do Parque Celestial está a todo vapor! Toda semana há atividades emocionantes e muitas recompensas. Chame seus amigos!\n[Requer nível 50 ou superior]"
		options := []map[string]interface{}{
			{"label": "Entrar na instância", "func": fmt.Sprintf("park_enter_%d", npcID)},
			{"label": "Consultar progresso", "func": fmt.Sprintf("park_status_%d", npcID)},
			{"label": "Regras", "func": fmt.Sprintf("park_rules_%d", npcID)},
			{"label": "Loja de pontos", "func": fmt.Sprintf("park_shop_%d", npcID)},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 1893 {
		npcName := "NPC 1893"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Desde a fundação da Legião, os demônios tentam destruir nossas conquistas. Após renascer, não se esqueça de entrar para uma Legião!"
		options := []map[string]interface{}{
			{"label": "Obter título militar", "func": fmt.Sprintf("army_get_title_%d", npcID)},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 1759 {
		npcName := "NPC 1759"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Recomendamos um grupo de pelo menos 2 jogadores. Cada integrante precisa ter a [Carta de Socorro Estranha], obtida com o Emissário de Instâncias na Cidade dos Elfos (309,169)."
		options := []map[string]interface{}{
			{"label": "Instância dos Vampiros (Fácil)", "func": fmt.Sprintf("quy_hut_mau_1_%d", npcID)},
			{"label": "Instância dos Vampiros (Normal)", "func": fmt.Sprintf("quy_hut_mau_2_%d", npcID)},
			{"label": "Instância dos Vampiros (Difícil)", "func": fmt.Sprintf("quy_hut_mau_3_%d", npcID)},
			{"label": "Concluir instância automaticamente", "func": fmt.Sprintf("quy_hut_mau_auto_%d", npcID)},
			{"label": "Instruções da instância", "func": fmt.Sprintf("quy_hut_mau_guide_%d", npcID)},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 1135 {
		npcName := "NPC 1135"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "A Torre Ilusória leva ao mundo demoníaco, onde os guerreiros podem treinar. Jogadores de nível 60 ou superior podem entrar.\nUma vez por semana, é possível gastar 999 de ouro para reiniciar o progresso no andar 1 (resgate as recompensas e saia da sala de treinamento antes). A nova semana começa à meia-noite de segunda-feira."
		options := []map[string]interface{}{
			{"label": "Desafiar a Torre Ilusória", "func": fmt.Sprintf("hmt_challenge_start_%d", npcID)},
			{"label": "Reiniciar progresso da Torre Ilusória", "func": fmt.Sprintf("hmt_reset_confirm_%d", npcID)},
			{"label": "Torre Ilusória", "func": fmt.Sprintf("hmt_guide_%d", npcID)},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 1142 {
		npcName := "NPC 1142"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Por ordem do Rei Demônio, protejo este andar e aceito seu desafio."
		options := []map[string]interface{}{
			{"label": "Por favor, me ensine", "func": fmt.Sprintf("hmt_guardian_fight_%d", npcID)},
			{"label": "Preciso me preparar primeiro", "func": fmt.Sprintf("hmt_cancel_%d", npcID)},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 1136 {
		npcName := "NPC 1136"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "Por ordem do Rei Demônio, sou responsável pelos teletransportes da Torre Ilusória. Somente quem derrotar a Sombra Demoníaca deste andar poderá subir ao próximo."
		options := []map[string]interface{}{
			{"label": "Teleporte da Torre Ilusória", "func": fmt.Sprintf("hmt_tele_generic_%d", npcID)},
			{"label": "Entrar no andar 252 da Torre Ilusória", "func": fmt.Sprintf("hmt_trans_252_%d", npcID)},
			{"label": "Ver informações de progresso da torre", "func": fmt.Sprintf("hmt_tower_info_%d", npcID)},
			{"label": "Salvar e sair da torre", "func": fmt.Sprintf("hmt_exit_%d", npcID)},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	if npcID == 280 {
		npcName := "Comerciante"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil {
				npcName = npc.Name
			}
		}

		content := "O que deseja comprar?"
		options := []map[string]interface{}{
			{"label": "Abrir loja", "func": "open_shop_45"},
			{"label": "Trocar equipamento de mascote", "func": "exchange_pet_equip"},
			{"label": "Missões relacionadas", "func": "related_quests_280"},
		}

		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
			h.logger.Error("Failed to send onList callback", zap.Error(err))
		}
		return nil, nil
	}

	// NPC 1571 is a wing-service NPC, not a direct-shop NPC. Keep the
	// materials shop as an explicit menu choice instead of bypassing the menu.
	if npcID == 1571 {
		npcName := "Emissário das Asas"
		if h.gameData != nil {
			if npc := h.gameData.GetNPC(npcID); npc != nil && npc.Name != "" {
				npcName = npc.Name
			}
		}
		options := []map[string]interface{}{
			{"label": "Remodelação das asas (penas)", "func": "wing_services_info_1571"},
			{"label": "Comprar adereços relacionados com asas", "func": "open_wing_shop_1571"},
			{"label": "Trocar pacote de Asas da Luz", "func": "wing_services_info_1571"},
			{"label": "Saiba mais sobre as asas", "func": "wing_services_info_1571"},
			{"label": "Saiba mais sobre as penas", "func": "wing_services_info_1571"},
		}
		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName,
			"Escolha o serviço que deseja consultar:", options); err != nil {
			h.logger.Error("Failed to open wing NPC menu", zap.Int("npc_id", npcID), zap.Error(err))
		}
		return nil, nil
	}

	interaction := h.buildNPCInteractionData(ctx.Context, characterID, npcID)

	if interaction.directShopID > 0 && !interaction.hasQuest {
		h.logger.Info("Directly opening shop for player",
			zap.Int64("character_id", characterID),
			zap.Int("npc_id", npcID),
			zap.Int("shop_id", interaction.directShopID))

		if err := sendDirectNPCShop(ctx, interaction.directShopID); err != nil {
			h.logger.Error("Failed to send direct npc shop callback", zap.Error(err))
		}
		return nil, nil
	}

	if err := ctx.Connection.SendCallbackSync("npcFuncInit", interaction.payload); err != nil {
		h.logger.Error("Failed to send npcFuncInit callback", zap.Error(err))
	}

	h.logger.Debug("NPC interaction initiated",
		zap.Int64("character_id", characterID),
		zap.Int("npc_id", npcID),
		zap.Int("state", interaction.npcState),
		zap.Bool("has_quest", interaction.hasQuest))

	return nil, nil
}
