// Open-sourced by BaoLT

// Combat NPC script handlers.
package npc

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func isChuMaDienEntryOpen(now time.Time) bool {
	local := now.In(models.GameTimezone)
	return local.Hour() == 13 && local.Minute() <= 5
}

func isFishingCompetitionOpen(now time.Time) bool {
	local := now.In(models.GameTimezone)
	return local.Weekday() == time.Sunday &&
		(local.Hour() > 14 || (local.Hour() == 14)) &&
		(local.Hour() < 15)
}

func (h *Handler) NpcScript(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	var funcID string
	switch v := args[0].(type) {
	case string:
		funcID = v
	case float64:
		funcID = fmt.Sprintf("%v", v)
	case int:
		funcID = fmt.Sprintf("%d", v)
	default:
		return nil, pkgerrors.ErrInvalidArgs
	}

	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	h.logger.Info("NPC script action triggered",
		zap.Int64("character_id", characterID),
		zap.String("func_id", funcID))

	if npcID, ok := npcInteractionIDFromScript(funcID); ok {
		interaction := h.buildNPCInteractionData(ctx.Context, characterID, npcID)
		if err := ctx.Connection.SendCallbackSync("npcFuncInit", interaction.payload); err != nil {
			h.logger.Error("Failed to send npcFuncInit callback from npcScript", zap.Error(err), zap.Int("npc_id", npcID))
		}
		return nil, nil
	}

	// Abyss of Flames uses the original four floor maps (517-520).
	// Validate the selected difficulty before moving the party. Persisting the
	// run and applying difficulty-specific monster/reward tuning are handled by
	// the dungeon runtime integration, not by this legacy public-map transport.
	if npcID, difficulty, ok := parseAbyssDungeonEntryFuncID(funcID); ok {
		// Reject malformed difficulty values before any party member is moved.
		if difficulty < 1 || difficulty > 3 {
			return nil, pkgerrors.ErrInvalidArgs
		}
		char, err := h.charService.GetByID(ctx.Context, characterID)
		if err != nil {
			return nil, err
		}
		if char.Level < 90 {
			ctx.Connection.SendCallback("onNpcMsg", npcID, "É necessário estar no nível 90 ou superior para entrar neste labirinto.")
			return nil, nil
		}
		// The original quest chain awards item 2845 (Truyền Thuyết Thâm Uyên),
		// whose description directs the player to this teleporter to open the
		// dungeon. Keep NPC 200 on the quest-opening flow; require the key item
		// here instead of letting any level-90 party enter directly.
		if h.itemService == nil {
			ctx.Connection.SendCallback("onNpcMsg", npcID, "Não foi possível validar o livro de entrada do labirinto.")
			return nil, nil
		}
		entryBooks, itemErr := h.itemService.CountCarriedItemsByTemplateID(ctx.Context, characterID, 2845)
		if itemErr != nil {
			return nil, itemErr
		}
		if entryBooks < 1 {
			ctx.Connection.SendCallback("onNpcMsg", npcID, "É necessário possuir o livro Lenda do Abismo recebido na missão de abertura.")
			return nil, nil
		}
		if h.groupService == nil {
			ctx.Connection.SendCallback("onNpcMsg", npcID, "O sistema de equipes está indisponível no momento.")
			return nil, nil
		}
		group, err := h.groupService.GetGroupByMember(ctx.Context, characterID)
		if err != nil {
			return nil, err
		}
		if group == nil {
			ctx.Connection.SendCallback("onNpcMsg", npcID, "Forme uma equipe antes de entrar no labirinto.")
			return nil, nil
		}
		if group.LeaderID != characterID {
			ctx.Connection.SendCallback("onNpcMsg", npcID, "Somente o líder da equipe pode iniciar o labirinto.")
			return nil, nil
		}

		// The historical guide requires at least three level-90+ participants.
		// Validate the whole active party before moving anyone, so a low-level
		// member cannot be pulled into the dungeon by the leader.
		eligibleMembers := make([]int64, 0, len(group.Members))
		for _, member := range group.Members {
			if member.AFK {
				continue
			}
			// Count only members who can actually be moved with the leader.
			// Offline group entries remain in the persisted roster but cannot
			// join this run and must not satisfy the minimum party size.
			if member.CharID != characterID {
				if h.rtmpServer == nil || h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(member.CharID, 10)) == nil {
					continue
				}
			}
			partyChar, getErr := h.charService.GetByID(ctx.Context, member.CharID)
			if getErr != nil {
				return nil, getErr
			}
			if partyChar == nil || partyChar.Level < 90 {
				ctx.Connection.SendCallback("onNpcMsg", npcID, "Todos os participantes ativos precisam estar no nível 90 ou superior.")
				return nil, nil
			}
			eligibleMembers = append(eligibleMembers, member.CharID)
		}
		if len(eligibleMembers) < 3 {
			ctx.Connection.SendCallback("onNpcMsg", npcID, "É necessário formar uma equipe com pelo menos 3 participantes ativos.")
			return nil, nil
		}

		if h.abyssRunRepository == nil {
			ctx.Connection.SendCallback("onNpcMsg", npcID, "O sistema de instâncias do labirinto está indisponível no momento.")
			return nil, nil
		}
		channelID := ctx.Connection.GetChannelID()
		if channelID <= 0 {
			ctx.Connection.SendCallback("onNpcMsg", npcID, "Não foi possível identificar o canal. Entre novamente no jogo.")
			return nil, nil
		}

		type abyssParticipant struct {
			id   int64
			conn *rtmp.Connection
		}
		participants := make([]abyssParticipant, 0, len(eligibleMembers))
		for _, memberID := range eligibleMembers {
			memberConn := ctx.Connection
			if memberID != characterID {
				memberConn = h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(memberID, 10))
			}
			if memberConn == nil || memberConn.GetChannelID() != channelID {
				ctx.Connection.SendCallback("onNpcMsg", npcID, "Todos os participantes precisam estar conectados no mesmo canal.")
				return nil, nil
			}
			participants = append(participants, abyssParticipant{id: memberID, conn: memberConn})
		}

		run, err := h.abyssRunRepository.CreateOrGetActive(ctx.Context, group.ID, characterID, channelID, difficulty)
		if err != nil {
			h.logger.Error("Failed to create or resume Abyss dungeon run", zap.Int64("group_id", group.ID), zap.Error(err))
			ctx.Connection.SendCallback("onNpcMsg", npcID, "Sua equipe já possui uma exploração ativa com outra configuração ou houve uma falha ao iniciar.")
			return nil, nil
		}
		for _, participant := range participants {
			if err := h.abyssRunRepository.AddMember(ctx.Context, run.ID, participant.id); err != nil {
				return nil, err
			}
		}

		// Move the complete validated party into one private instance. SceneManager
		// removes them from public map rooms and scopes visibility by run ID.
		safeX, safeY := h.sceneService.GetSafePoint(517)
		// Persist all destination positions before moving anyone. A database
		// failure therefore cannot strand only part of the party in the instance.
		for _, participant := range participants {
			if err := h.charService.UpdatePosition(ctx.Context, participant.id, character.Position{MapID: 517, X: safeX, Y: safeY}); err != nil {
				h.logger.Error("Failed to persist Abyss entry position", zap.Int64("character_id", participant.id), zap.Error(err))
				return nil, err
			}
		}
		for _, participant := range participants {
			oldMapID, _ := participant.conn.GetSceneInfo()
			if oldMapID > 0 {
				h.sceneManager.BroadcastToConnectionScene(participant.conn, channelID, oldMapID, participant.conn.ID, "onCharLeaveScene", participant.id)
			}
			h.sceneManager.EnterInstance(channelID, 517, run.ID, participant.conn)
			memberChar, getErr := h.charService.GetByID(ctx.Context, participant.id)
			if getErr == nil && memberChar != nil {
				memberChar.MapID, memberChar.PosX, memberChar.PosY = 517, safeX, safeY
				_ = rtmputils.UpsertSocialPresence(ctx.Context, h.presenceStore, participant.id, memberChar.Name, 517, safeX, safeY, channelID)
			}
			if err := h.sendSceneResetCallbacks(participant.conn); err != nil {
				h.logger.Warn("Failed to reset Abyss scene callbacks", zap.Int64("character_id", participant.id), zap.Error(err))
			}
			_ = participant.conn.SendCallback("onSceneEnter", 517, safeX, safeY, -1)
			participant.conn.ResetSceneEntryRateLimits()
		}
		// Populate only after the whole party has entered, so every client sees
		// all teammates and never sees players from the public map or other runs.
		for _, participant := range participants {
			h.scenePopulationDeps().PushOnCreateChars(ctx.Context, participant.conn, channelID, 517, participant.id)
		}
		ctx.Connection.SendCallback("onBlueMsg", fmt.Sprintf("Labirinto iniciado — dificuldade %s.", abyssDungeonDifficultyName(difficulty)))
		return nil, nil
	}

	if strings.HasPrefix(funcID, "abyss_dungeon_guide_") {
		npcID, _ := strconv.Atoi(strings.TrimPrefix(funcID, "abyss_dungeon_guide_"))
		if npcID != 1559 {
			return nil, pkgerrors.ErrInvalidArgs
		}
		guide := "Labirinto das Chamas do Abismo\n\nReúna uma equipe com pelo menos 3 participantes ativos, todos no nível 90 ou superior. Somente o líder pode iniciar a exploração.\n\nFácil: para aprender as mecânicas.\nNormal: desafio equilibrado.\nPesadelo: desafio extremo.\n\nO labirinto possui quatro andares (517 a 520). A dificuldade escolhida deverá ser aplicada à execução inteira, incluindo monstros, chefes e recompensas."
		ctx.Connection.SendCallback("a", guide)
		return nil, nil
	}

	if strings.HasPrefix(funcID, "buy_fairy_") {
		if tid, err := strconv.Atoi(funcID[len("buy_fairy_"):]); err == nil {
			h.buyFairy(ctx, tid)
		}
		return nil, nil
	}

	if strings.HasPrefix(funcID, "transport_") {
		parts := strings.Split(funcID, "_")
		if len(parts) == 5 {
			mapID, _ := strconv.Atoi(parts[1])
			cost, _ := strconv.Atoi(parts[2])

			char, err := h.charService.GetByID(ctx.Context, characterID)
			if err != nil {
				h.logger.Error("Failed to get character", zap.Error(err))
				return nil, err
			}

			if int(char.MoneyBind) < cost {
				h.logger.Info("Not enough money", zap.Int64("charID", characterID))
				return nil, nil
			}

			char.MoneyBind -= int64(cost)

			ctx.Connection.SendCallback("onUPP", map[string]interface{}{
				"moneyBind": char.MoneyBind,
			})
			ctx.Connection.SendCallback("onBlueMsg", fmt.Sprintf("Você perdeu %d Cédulas de Prata.", cost))

			if err := h.teleportToMap(ctx, characterID, mapID); err != nil {
				return nil, err
			}

			return nil, nil
		}
	}

	if strings.HasPrefix(funcID, "hlvt_next_floor_") {
		idStr := funcID[len("hlvt_next_floor_"):]
		id, _ := strconv.Atoi(idStr)
		targetMap := 0
		if id >= 2293 && id <= 2299 {
			targetMap = 80 + (id - 2293)
		} else if id == 2300 {
			targetMap = 79
		}

		if targetMap > 0 {
			if err := h.teleportToMap(ctx, characterID, targetMap); err != nil {
				return nil, err
			}
		} else {
			ctx.Connection.SendCallback("onNpcMsg", id, "Este andar ainda não foi aberto ou não há caminho para continuar.")
		}
		return nil, nil
	}

	if strings.HasPrefix(funcID, "hlvt_explore_more_") {
		idStr := funcID[len("hlvt_explore_more_"):]
		id, _ := strconv.Atoi(idStr)
		ctx.Connection.SendCallback("onNpcMsg", id, "Este recurso ainda está em desenvolvimento.")
		return nil, nil
	}

	if strings.HasPrefix(funcID, "hlvt_boss_current_") {
		idStr := funcID[len("hlvt_boss_current_"):]
		id, _ := strconv.Atoi(idStr)
		floor := id - 2300
		ctx.Connection.SendCallback("a", fmt.Sprintf("Andar do chefe do desafio em grupo: %d", floor))
		return nil, nil
	}

	if strings.HasPrefix(funcID, "hlvt_kick_out_") {
		idStr := funcID[len("hlvt_kick_out_"):]
		id, _ := strconv.Atoi(idStr)
		ctx.Connection.SendCallback("onNpcMsg", id, "Este recurso ainda está em desenvolvimento.")
		return nil, nil
	}

	if strings.HasPrefix(funcID, "hlvt_continue_") {
		idStr := funcID[len("hlvt_continue_"):]
		id, _ := strconv.Atoi(idStr)
		ctx.Connection.SendCallback("onNpcMsg", id, "Este recurso ainda está em desenvolvimento.")
		return nil, nil
	}

	if strings.HasPrefix(funcID, "farm_map_1_") {
		if err := h.teleportToMap(ctx, characterID, 57); err != nil {
			return nil, err
		}
		return nil, nil
	}
	if strings.HasPrefix(funcID, "farm_map_2_") {
		if err := h.teleportToMap(ctx, characterID, 58); err != nil {
			return nil, err
		}
		return nil, nil
	}
	if strings.HasPrefix(funcID, "farm_quests_") {
		idStr := funcID[len("farm_quests_"):]
		npcID, _ := strconv.Atoi(idStr)
		ctx.Connection.SendCallback("onNpcMsg", npcID, "Não há novas missões da fazenda no momento.")
		return nil, nil
	}
	if handled, err := h.handleFarmScriptAction(ctx, characterID, funcID); handled || err != nil {
		return nil, err
	}

	if strings.HasPrefix(funcID, "plant_short_term_") || strings.HasPrefix(funcID, "plant_long_term_") {
		idStr := funcID[strings.LastIndex(funcID, "_")+1:]
		npcID, _ := strconv.Atoi(idStr)
		cropIDs := []int{1229, 1230, 1231, 1232, 1233, 1234, 1235, 1236, 1239, 1240, 1525, 1526, 1527, 1528, 1529}
		cropOptions := make([]map[string]interface{}, 0, len(cropIDs))
		for _, id := range cropIDs {
			label := fmt.Sprintf("Cultivo %d", id)
			if h.gameData != nil {
				if npc := h.gameData.GetNPC(id); npc != nil {
					label = fmt.Sprintf("%s (Lv %d)", npc.Name, int(npc.Lv))
				}
			}
			cropOptions = append(cropOptions, map[string]interface{}{
				"label": label,
				"func":  fmt.Sprintf("plant_crop_%d_%d", id, npcID),
			})
		}
		ctx.Connection.SendCallback("onList", npcID, "Plantio", "Escolha o cultivo que deseja plantar:", cropOptions)
		return nil, nil
	}

	if strings.HasPrefix(funcID, "plant_special_") {
		idStr := funcID[len("plant_special_"):]
		npcID, _ := strconv.Atoi(idStr)
		options := []map[string]interface{}{
			{"label": "Plantar árvore-da-fortuna (requer semente)", "func": fmt.Sprintf("plant_money_tree_%d", npcID)},
		}
		ctx.Connection.SendCallback("onList", npcID, "Cultivos especiais", "Escolha um cultivo especial:", options)
		return nil, nil
	}

	if strings.HasPrefix(funcID, "farm_operation_") {
		idStr := funcID[len("farm_operation_"):]
		npcID, _ := strconv.Atoi(idStr)
		options := []map[string]interface{}{
			{"label": "Usar fertilizante de crescimento", "func": fmt.Sprintf("farm_use_booster_%d", npcID)},
			{"label": "Colher imediatamente", "func": fmt.Sprintf("farm_harvest_now_%d", npcID)},
			{"label": "Remover plantação", "func": fmt.Sprintf("farm_destroy_%d", npcID)},
		}
		ctx.Connection.SendCallback("onList", npcID, "Ações da fazenda", "O que deseja fazer?", options)
		return nil, nil
	}

	if strings.HasPrefix(funcID, "farm_harvest_now_") {
		idStr := funcID[len("farm_harvest_now_"):]
		npcID, _ := strconv.Atoi(idStr)
		ctx.Connection.SendCallback("onNpcMsg", npcID, "Você ainda não plantou nada.")
		return nil, nil
	}

	if strings.HasPrefix(funcID, "farm_destroy_") {
		idStr := funcID[len("farm_destroy_"):]
		npcID, _ := strconv.Atoi(idStr)
		ctx.Connection.SendCallback("onNpcMsg", npcID, "Você não é o proprietário deste terreno e não possui cultivos aqui; portanto, não pode realizar ações nele.")
		return nil, nil
	}

	if strings.HasPrefix(funcID, "farm_use_booster_") || strings.HasPrefix(funcID, "plant_money_tree_") {
		idStr := funcID[strings.LastIndex(funcID, "_")+1:]
		npcID, _ := strconv.Atoi(idStr)
		ctx.Connection.SendCallback("onNpcMsg", npcID, "Este recurso ainda está em desenvolvimento.")
		return nil, nil
	}

	if strings.HasPrefix(funcID, "view_planting_guide_") {
		guide := `1. Para plantar, primeiro é necessário aprender a habilidade de cultivo. Ao atingir o nível 50, vá à Vila Diaoling e procure o Mestre das Profissões de Vida.
2. Para plantar, é preciso ter um terreno. Vá à Fazenda Mágica e escolha um espaço vazio. Existem cultivos de curta e longa duração, de níveis baixo e alto. Quanto maior o nível exigido pelo cultivo, maior deverá ser seu nível na habilidade.
3. Quando o cultivo amadurecer, colha-o imediatamente; caso contrário, outros jogadores poderão colher por você. Cultivos de curta duração podem ser totalmente roubados, enquanto os de longa duração deixam parte da produção. Se não for colhido em até 20 minutos após amadurecer, o cultivo murchará e será necessário plantar novamente.`
		ctx.Connection.SendCallback("a", guide)
		return nil, nil
	}

	if strings.HasPrefix(funcID, "chu_ma_dien_enter_") {
		idStr := funcID[len("chu_ma_dien_enter_"):]
		npcID, parseErr := strconv.Atoi(idStr)
		if parseErr != nil || npcID <= 0 {
			return nil, pkgerrors.ErrInvalidArgs
		}

		if !isChuMaDienEntryOpen(time.Now()) {
			ctx.Connection.SendCallback("onNpcMsg", npcID, "Todos os dias, das 13h às 13h05, entre no Canal 7 para acessar o Templo dos Demônios!")
			return nil, nil
		}

		char, err := h.charService.GetByID(ctx.Context, characterID)
		if err != nil {
			return nil, err
		}
		if char == nil || char.Level < 120 {
			ctx.Connection.SendCallback("onNpcMsg", npcID, "É necessário estar no nível 120 ou superior para entrar no Templo dos Demônios.")
			return nil, nil
		}
		if h.groupService == nil {
			ctx.Connection.SendCallback("onNpcMsg", npcID, "O sistema de equipes está indisponível no momento.")
			return nil, nil
		}
		group, err := h.groupService.GetGroupByMember(ctx.Context, characterID)
		if err != nil {
			return nil, err
		}
		if group == nil {
			ctx.Connection.SendCallback("onNpcMsg", npcID, "Forme uma equipe com pelo menos 3 participantes antes de entrar no Templo dos Demônios.")
			return nil, nil
		}
		if group.LeaderID != characterID {
			ctx.Connection.SendCallback("onNpcMsg", npcID, "Somente o líder da equipe pode inscrever o grupo no Templo dos Demônios.")
			return nil, nil
		}

		activeMembers := 0
		for _, member := range group.Members {
			if member.AFK {
				continue
			}
			if member.CharID != characterID {
				if h.rtmpServer == nil || h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(member.CharID, 10)) == nil {
					continue
				}
			}
			memberChar, getErr := h.charService.GetByID(ctx.Context, member.CharID)
			if getErr != nil {
				return nil, getErr
			}
			if memberChar == nil || memberChar.Level < 120 {
				ctx.Connection.SendCallback("onNpcMsg", npcID, "Todos os participantes ativos precisam estar no nível 120 ou superior.")
				return nil, nil
			}
			activeMembers++
		}
		if activeMembers < 3 {
			ctx.Connection.SendCallback("onNpcMsg", npcID, "O Templo dos Demônios exige pelo menos 3 participantes ativos na equipe.")
			return nil, nil
		}
		if activeMembers > 5 {
			ctx.Connection.SendCallback("onNpcMsg", npcID, "O Templo dos Demônios aceita equipes de no máximo 5 participantes ativos.")
			return nil, nil
		}

		if err := h.teleportToMap(ctx, characterID, 2005); err != nil {
			return nil, err
		}
		return nil, nil
	}

	if strings.HasPrefix(funcID, "chu_ma_dien_guide_") {
		guide := `1. Todos os dias, das 13h às 13h05, posso ajudar jogadores de nível 120 ou superior a entrar no Templo dos Demônios. São aceitos apenas 5 grupos, com pelo menos 3 integrantes cada (recomendamos grupos de 5).
2. Ao entrar no Templo dos Demônios, esteja sempre preparado para lutar! Os demônios aparecerão após 2 minutos.
3. Se sair do Templo dos Demônios depois de entrar, você não poderá retornar no mesmo dia.`
		ctx.Connection.SendCallback("a", guide)
		return nil, nil
	}

	if strings.HasPrefix(funcID, "quy_hut_mau_1_") || strings.HasPrefix(funcID, "quy_hut_mau_2_") || strings.HasPrefix(funcID, "quy_hut_mau_3_") {
		idStr := funcID[strings.LastIndex(funcID, "_")+1:]
		npcID, _ := strconv.Atoi(idStr)

		if h.groupService != nil {
			isLeader, err := h.groupService.IsGroupLeader(ctx.Context, characterID)
			if err != nil || !isLeader {
				ctx.Connection.SendCallback("onNpcMsg", npcID, "Você não é o líder do grupo.")
				return nil, nil
			}
		}

		if err := h.teleportToMap(ctx, characterID, 69); err != nil {
			return nil, err
		}
		return nil, nil
	}

	if strings.HasPrefix(funcID, "quy_hut_mau_auto_") {
		idStr := funcID[strings.LastIndex(funcID, "_")+1:]
		npcID, _ := strconv.Atoi(idStr)
		ctx.Connection.SendCallback("onNpcMsg", npcID, "Este recurso ainda está em desenvolvimento.")
		return nil, nil
	}

	if strings.HasPrefix(funcID, "quy_hut_mau_guide_") {
		guide := `1. Cada participante precisa levar o item de entrada para criar a instância.
2. Quem criar a instância será automaticamente o líder. Somente o líder poderá aceitar e entregar as missões da instância; os demais membros devem seguir as orientações do sistema.
3. Dentro da instância, é possível sair do grupo e formar outro a qualquer momento, mas não é possível trocar o líder.
4. Ao mudar de canal, você será expulso da instância.
5. Se sua conexão cair dentro da instância, ao entrar novamente escolha o mesmo canal. Se escolher outro canal, será expulso.
6. Se o líder sair da instância, não será possível continuar as missões.`
		ctx.Connection.SendCallback("a", guide)
		return nil, nil
	}

	if strings.HasPrefix(funcID, "hmt_challenge_start_") {
		idStr := funcID[len("hmt_challenge_start_"):]
		npcID, _ := strconv.Atoi(idStr)
		options := []map[string]interface{}{
			{"label": "Ok", "func": fmt.Sprintf("hmt_tele_515_%d", npcID)},
			{"label": "Cancelar", "func": fmt.Sprintf("hmt_cancel_%d", npcID)},
		}
		ctx.Connection.SendCallback("onList", npcID, "Desafio da Torre Ilusória", "Deseja entrar na Torre Ilusória?", options)
		return nil, nil
	}

	if strings.HasPrefix(funcID, "hmt_tele_515_") {
		if err := h.teleportToMap(ctx, characterID, 515); err != nil {
			return nil, err
		}
		return nil, nil
	}

	if strings.HasPrefix(funcID, "hmt_reset_confirm_") {
		ctx.Connection.SendCallback("resetHMTAlert", 999)
		return nil, nil
	}

	if strings.HasPrefix(funcID, "hmt_guide_") {
		guide := `1. É possível desafiar a Torre Ilusória sem limite de tentativas. Quanto mais alto o andar (até o limite de 400), maiores serão as recompensas de treinamento. Cada andar concluído fica registrado permanentemente, sem necessidade de repeti-lo.
2. O treinamento garante experiência e oferece a chance de obter Essência de Obsidiana e Insígnia da Ilusão. Personagens com montaria evoluída até o nível 8 também podem receber Poção Avançada de Evolução.
3. A cada 10 minutos de treinamento, você recebe uma recompensa. Se permanecer por tempo excessivo, deixará de receber recompensas; saia e entre novamente.
4. A sala avançada comporta até 5 pessoas. Cada jogador pode treinar uma vez por dia, consumindo pontos de batalha, por até 6 horas. Após 120 minutos, outro jogador poderá tomar a sala.
5. A sala pública não limita o número de participantes nem de entradas. Cada sessão pode durar até 9 horas, mas as recompensas são menores que as da sala avançada.
6. Diariamente, das 3h às 8h, as salas passam por manutenção e não podem ser acessadas.
7. Na sala de treinamento, é necessário ter uma equipe de mascotes de combate para proteger o jogador.
8. Uma vez por semana, é possível gastar 999 de ouro para reiniciar o progresso dos desafios a partir do andar 1. Antes disso, saia da Sala de Treinamento e resgate as recompensas. A nova semana começa à meia-noite de segunda-feira.`
		ctx.Connection.SendCallback("a", guide)
		return nil, nil
	}

	if strings.HasPrefix(funcID, "hmt_cancel_") {
		return nil, nil
	}

	if strings.HasPrefix(funcID, "hmt_guardian_fight_") {
		idStr := funcID[len("hmt_guardian_fight_"):]
		npcID, _ := strconv.Atoi(idStr)
		ctx.Connection.SendCallback("onNpcMsg", npcID, "Este recurso ainda está em desenvolvimento.")
		return nil, nil
	}

	if strings.HasPrefix(funcID, "hmt_trans_252_") {
		idStr := funcID[len("hmt_trans_252_"):]
		npcID, _ := strconv.Atoi(idStr)
		ctx.Connection.SendCallback("onNpcMsg", npcID, "Os desafios devem ser concluídos em ordem. Você ainda não desafiou o andar 252 e não pode avançar.")
		return nil, nil
	}

	if strings.HasPrefix(funcID, "hmt_tower_info_") {
		ctx.Connection.SendCallback("a", "Andares desafiados: 0")
		return nil, nil
	}

	if strings.HasPrefix(funcID, "hmt_exit_") || strings.HasPrefix(funcID, "hmt_tele_generic_") {
		if err := h.teleportToMap(ctx, characterID, 38); err != nil {
			return nil, err
		}
		return nil, nil
	}

	if strings.HasPrefix(funcID, "park_enter_") {
		if err := h.teleportToMap(ctx, characterID, 515); err != nil {
			return nil, err
		}
		return nil, nil
	}

	if strings.HasPrefix(funcID, "park_status_") {
		ctx.Connection.SendCallback("a", "Progresso do Festival do Parque Celestial: fase 1")
		return nil, nil
	}

	if strings.HasPrefix(funcID, "park_rules_") {
		rules := `1. Forme uma equipe para participar do Parque Celestial. Cada fase concluída concede uma recompensa.
2. Você pode entrar e sair do Parque Celestial a qualquer momento. Fases não concluídas podem ser retomadas depois, inclusive com outra equipe, mas cada fase concede recompensa apenas uma vez.
3. Se os membros da equipe tiverem progressos diferentes, será considerado o maior progresso. Não será possível voltar para receber recompensas de fases anteriores já ultrapassadas; procure formar equipe com jogadores de progresso semelhante.
4. Manuais de desafio podem reduzir a dificuldade de algumas fases. Enquanto o Parque Celestial estiver aberto, há chance de obtê-los ao concluir 10 rodadas de missões da academia, missões de patrulha ou missões de 200 rodadas.
5. O progresso do Parque Celestial é reiniciado após a manutenção semanal de quinta-feira.`
		ctx.Connection.SendCallback("a", rules)
		return nil, nil
	}

	if strings.HasPrefix(funcID, "park_shop_") {
		if err := ctx.Connection.SendCallbackSync("openShopById", 7); err != nil {
			h.logger.Error("Failed to send openShopById callback", zap.Error(err))
		}
		return nil, nil
	}

	if strings.HasPrefix(funcID, "army_get_title_") {
		idStr := funcID[len("army_get_title_"):]
		npcID, _ := strconv.Atoi(idStr)
		ctx.Connection.SendCallback("onSystemSay", npcID, "Você já recebeu o título da Legião. Só poderá receber outro quando o atual expirar!")
		return nil, nil
	}

	switch funcID {
	case "trade_func":
		h.logger.Info("Opening shop for player", zap.Int64("character_id", characterID))
		if err := ctx.Connection.SendCallbackSync("openShopById", 1); err != nil {
			h.logger.Error("Failed to send openShopById callback", zap.Error(err))
		}
	case "quest_func":
		h.logger.Info("Opening quest list for player", zap.Int64("character_id", characterID))
		questData := map[string]interface{}{
			"qid": 1,
			"st":  1,
			"data": map[string]interface{}{
				"id":   1,
			"name": "Missão de teste",
				"type": 1,
			},
		}

		if err := ctx.Connection.SendCallbackSync("onAddChaQuest", questData); err != nil {
			h.logger.Error("Failed to send onAddChaQuest callback", zap.Error(err))
		}
	case "gwc_register":
		hasGuild, err := h.hasGuildMembership(ctx.Context, characterID)
		if err != nil {
			return nil, err
		}
		if !hasGuild {
			ctx.Connection.SendCallback("onNpcMsg", 211, "Você ainda não entrou em uma guilda.")
			return nil, nil
		}
	case "gwc_enter_map":
		hasGuild, err := h.hasGuildMembership(ctx.Context, characterID)
		if err != nil {
			return nil, err
		}
		if !hasGuild {
			ctx.Connection.SendCallback("onNpcMsg", 211, "Você ainda não entrou em uma guilda.")
			return nil, nil
		}
		if err := h.teleportToPosition(ctx, characterID, 54, 2600, 760); err != nil {
			return nil, err
		}
		return nil, nil
	case "gwc_view_team":
			ctx.Connection.SendCallback("a", "Lista de equipes")
	case "gwc_view_rules":
		ctx.Connection.SendCallback("a", "Informações")
	case "gwc_reward_personal_loss":
			ctx.Connection.SendCallback("onSystemSay", "As recompensas individuais podem ser resgatadas em até 3 dias após o término da Guerra de Guildas!")
	case "gwc_reward_ranking_month":
		ctx.Connection.SendCallback("onNpcMsg", 211, "O sistema de campo de batalha ainda está em desenvolvimento.")
	case "startConstruction":
		return guildBuildCallbackID(ctx.Connection, guildBuildConstructID), nil
	case "buildInfo":
		if err := ctx.Connection.SendCallback("onShowBuildInfo", guildBuildCallbackID(ctx.Connection, guildBuildInfoFallbackID)); err != nil {
			return nil, err
		}
		return nil, nil
	case "showGuildWarehouse":
		if err := ctx.Connection.SendCallback("onShowGuildWarehouse", guildBuildWarehouseFallback); err != nil {
			return nil, err
		}
		return nil, nil
	case "showDonatePanel":
		if err := ctx.Connection.SendCallback("onShowDonatePanel", guildBuildWarehouseFallback); err != nil {
			return nil, err
		}
		return nil, nil
	case "receive_x2_spirit", "receive_double_exp", "exchange_war_god_token", "receive_ma_huyet", "view_activity_points":
		ctx.Connection.SendCallback("onNpcMsg", 186, "Este recurso ainda está em desenvolvimento.")
	case "enter_secret_realm", "receive_ranking_reward", "receive_speed_ranking_reward", "secret_realm_guide":
		ctx.Connection.SendCallback("onNpcMsg", 2351, "Este recurso ainda está em desenvolvimento.")
	case "enter_waiting_room_1", "enter_waiting_room_2", "enter_waiting_room_3", "receive_room_ranking_reward", "waiting_room_guide":
		ctx.Connection.SendCallback("onNpcMsg", 2071, "Este recurso ainda está em desenvolvimento.")
	case "register_activity", "view_rules":
		ctx.Connection.SendCallback("onNpcMsg", 47, "Este recurso ainda está em desenvolvimento.")
	case "open_shop_45":
		if err := ctx.Connection.SendCallbackSync("onOpenShop", 45); err != nil {
			h.logger.Error("Failed to send onOpenShop callback", zap.Error(err))
		}
	case "exchange_pet_equip":
		if err := ctx.Connection.SendCallbackSync("openShopById", 1); err != nil {
			h.logger.Error("Failed to send openShopById callback", zap.Error(err))
		}
	case "related_quests_280":
		ctx.Connection.SendCallback("onNpcMsg", 280, "Não há missões disponíveis no momento.")
	case "clan_training_ask":
			ctx.Connection.SendCallback("onNpcMsg", 1153, "Você ainda não desafiou a missão de treinamento desta família. Procure o Ancião Wu.")
	case "view_battle":
		ctx.Connection.SendCallback("onNpcMsg", 1153, "Este recurso ainda está em desenvolvimento.")
	case "close_dialog":
	case "adopt_free_fairy":
		h.adoptFreeFairy(ctx)
	case "buy_other_fairy":
		h.listBuyableFairies(ctx)
	case "fairy_info":
		npcID := 1637
		npcName := "Fadinha"
		content := "Saiba mais sobre a Fadinha:"
		options := []map[string]interface{}{
			{"label": "Obter Fadinha", "func": "adopt_free_fairy"},
			{"label": "Evoluir Fadinha", "func": "fairy_level_up"},
			{"label": "Cuidar da Fadinha", "func": "fairy_feed"},
			{"label": "Fortalecer Fadinha", "func": "fairy_enhance"},
			{"label": "Como proteger o mestre", "func": "fairy_guard_guide"},
		}
		ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options)
	case "fairy_level_up":
		msg := `【Evolução da Fadinha】
A Fadinha começa no nível 1 e pode chegar ao nível 20. Use [Frutas de Fada] para conceder experiência às fadinhas. Quando acumularem experiência suficiente, elas subirão de nível. As [Frutas de Fada] podem ser trocadas por pontos de batalha de mascotes na Loja de Recompensas de Batalha de Dongxuan.`
		ctx.Connection.SendCallback("a", msg)
	case "fairy_feed":
		msg := `【Cuidados com a Fadinha】
Enquanto estiver protegendo o personagem, a fadinha perderá saciedade conforme o número de batalhas. Alimente-a com materiais de fabricação para recuperar a saciedade. Quanto maior a saciedade, maior será seu poder de proteção e os atributos de apoio concedidos ao personagem.`
		ctx.Connection.SendCallback("a", msg)
	case "fairy_enhance":
		msg := `【Fortalecimento da Fadinha】
Cuide da fadinha para aumentar seus atributos de crescimento. Cada cuidado concede pontos de crescimento. Quando a barra estiver cheia, o nível de crescimento e o multiplicador de atributos da fadinha aumentarão. Existem cinco estágios de qualidade (branco, verde, azul, roxo e laranja), cada um com níveis de 1 a 10. Ao avançar um estágio, o poder de proteção também aumenta.`
		ctx.Connection.SendCallback("a", msg)
	case "fairy_guard_guide":
		msg := `【Como proteger o mestre】
Quando a fadinha estiver no estado de {Proteção}, poderá aumentar cinco atributos próprios (resistência, força, destreza, espírito e inteligência). Quanto maiores forem os atributos da fadinha e seu poder de proteção, maiores serão os bônus concedidos ao personagem.`
		ctx.Connection.SendCallback("a", msg)
	case "auto_cultivation":
		ctx.Connection.SendCallback("onNpcMsg", 434, "Este recurso ainda está em desenvolvimento.")
	case "potential_drug_use", "potential_drug_info", "potential_drug_count":
		ctx.Connection.SendCallback("onNpcMsg", 1666, "Este recurso ainda está em desenvolvimento.")
	case "fishing_enter":
		if h.charService == nil {
			return nil, pkgerrors.ErrSystemError
		}
		char, err := h.charService.GetByID(ctx.Context, characterID)
		if err != nil {
			return nil, err
		}
		if char == nil || char.Level < 50 {
			ctx.Connection.SendCallback("onNpcMsg", 1572, "É necessário estar no nível 50 ou superior para participar da Competição de Pesca.")
			break
		}
		if ctx.Connection.GetChannelID() != 1 {
			ctx.Connection.SendCallback("onNpcMsg", 1572, "A Competição de Pesca acontece exclusivamente no Canal 1.")
			break
		}
		if !isFishingCompetitionOpen(time.Now()) {
			ctx.Connection.SendCallback("onNpcMsg", 1572, "A Competição de Pesca acontece aos domingos, das 14h às 15h, no Canal 1.")
			break
		}
		mapID, _ := ctx.Connection.GetSceneInfo()
		if mapID != 9 {
			ctx.Connection.SendCallback("onNpcMsg", 1572, "Durante o horário do evento, vá à área da Competição de Pesca na Cidade de Dongxuan (mapa 9), Canal 1.")
			break
		}
		ctx.Connection.SendCallback("onNpcMsg", 1572, "A Competição de Pesca está aberta. Troque seus pontos de pesca durante o período do evento. Os três maiores pontuadores recebem as recompensas especiais.")
	case "fishing_rules":
		ctx.Connection.SendCallback("onNpcMsg", 1572, "Regras da Competição de Pesca:\\n1. Acontece todos os domingos, das 14h às 15h, no Canal 1, área da Cidade de Dongxuan (mapa 9).\\n2. É necessário estar no nível 50 ou superior.\\n3. Troque os pontos de pesca durante o período do evento.\\n4. Os três jogadores com maior pontuação recebem as recompensas especiais, incluindo título, experiência e Cédulas de Ouro.")
	case "fishing_ranking":
		ctx.Connection.SendCallback("onNpcMsg", 1572, "A consulta do ranking da Competição de Pesca ainda não está integrada. Nenhuma classificação foi confirmada pelo servidor.")
	case "fishing_reward":
		ctx.Connection.SendCallback("onNpcMsg", 1572, "O resgate das recompensas da Competição de Pesca ainda não está integrado. Nenhuma recompensa foi marcada como disponível.")
	case "battlefield_get_title":
		ctx.Connection.SendCallback("onNpcMsg", 1860, "Este recurso ainda está em desenvolvimento.")
	case "battlefield_view_rewards":
		ctx.Connection.SendCallback("a", "Você possui um total de X Medalhas de Herói.")
	case "battlefield_extra_reward":
		ctx.Connection.SendCallback("onSystemSay", 1860, "Resgate as recompensas extras no Canal 1.")
	case "battlefield_guide":
		guide := `1. Às sextas-feiras, das 20h40 às 21h, o sistema anunciará o evento para que os jogadores se preparem. Das 21h às 22h, entre no Campo de Batalha 3 contra 3 pelo ícone correspondente no topo da tela. Durante o evento, é possível entrar a qualquer momento.
2. Ao entrar, forme uma sala com 3 jogadores. Quem criar a sala será o líder. Quando os demais estiverem prontos, o líder deverá clicar em "Começar" para que o sistema organize o confronto com outras salas.
3. As partidas serão organizadas conforme os combatentes de cada sala. Após cada batalha, HP e MP serão totalmente restaurados, sem penalidade. Uma sala que perder 5 vezes seguidas receberá o bônus Incentivo de Moral, que aumenta o ataque em 20%, acumulando até 100%. O bônus desaparece após uma vitória.
4. Ao fim de cada partida, cada jogador recebe pontos conforme o resultado. A classificação final será baseada nesses pontos e determinará a quantidade de Medalhas de Herói distribuídas. Todos os jogadores com pontuação acima de zero entram no ranking.
5. As Medalhas de Herói podem ser trocadas por itens de purificação de artefatos secundários na Loja de Recompensas de Batalha da Cidade de Dongxuan (290,160). Com uma quantidade suficiente de medalhas, também é possível visitar o Sacerdote de Pangbei na Cidade de Pangbei para trocar por um título especial. As medalhas não serão consumidas; o título dura apenas um mês.
6. Se não receber a recompensa após o evento, vá ao Canal 1 da Cidade de Pangbei (210,90) e fale com o Sacerdote de Pangbei para resgatá-la. As recompensas ficam disponíveis somente até a manhã da manutenção semanal de quinta-feira.`
		ctx.Connection.SendCallback("a", guide)
	case "dye_self":
		ctx.Connection.SendCallback("showColorPanel", 2)
	case "dye_wings_orange":
		ctx.Connection.SendCallback("onNpcMsg", 1502, "Somente as Asas de Anjo Dourado, Asas do Céu Azul Dourado e Asas Demoníacas Douradas podem ser tingidas.")
	case "dye_wings_war_god":
		ctx.Connection.SendCallback("onNpcMsg", 1502, "Para tingir as Asas do Deus da Guerra, é necessário consumir 1 Certificado do Deus da Guerra!")
	case "change_wing_peacock":
		ctx.Connection.SendCallback("onNpcMsg", 1502, "Itens insuficientes.")
	case "dye_wings_timed", "change_char_shape":
		ctx.Connection.SendCallback("onNpcMsg", 1502, "Este recurso ainda está em desenvolvimento.")
	case "dye_how_to":
		howTo := `1. O tingimento custa uma quantidade de prata e exige alguns materiais. Para tingir o personagem, são necessárias 3 Flores das Sete Cores; para tingir um mascote, são necessárias 3 Gramas Arco-Íris.
2. As Flores das Sete Cores e a Grama Arco-Íris podem ser compradas na loja ou obtidas em missões de evento e da fazenda.
3. Para tingir asas, são necessárias 10 Penas Multicoloridas. Durante o processo, uma entre duas cores será escolhida aleatoriamente. Escolha as asas que deseja tingir!
4. Ao tingir asas, também existe a chance de obter uma aparência especial!
5. A aparência de asas por tempo limitado será substituída pela nova aparência temporária.`
		ctx.Connection.SendCallback("a", howTo)
	case "enter_zodiac_palace":
		ctx.Connection.SendCallback("onNpcMsg", 1700, "Este recurso ainda está em desenvolvimento.")
	case "zodiac_info":
		info := `1. Somente jogadores de nível 80 ou superior podem entrar no Palácio Astral e desafiar seu Guardião.
2. Ao desafiar os Doze Palácios Astrais, você receberá Fragmentos Astrais do palácio correspondente. Eles aceleram o treinamento dos atributos astrais. Depois de iniciar o treinamento, será possível desafiar o palácio correspondente, individualmente ou em grupo.
3. Cada palácio possui até 12 níveis. Os desafios devem ser feitos em ordem crescente; quanto maior o nível do Palácio Astral, mais Fragmentos Astrais serão recebidos.
4. A avaliação do desafio considera o tempo gasto e o número de vezes que o personagem morreu.`
		ctx.Connection.SendCallback("a", info)
	case "zodiac_title_guide":
		guide := `1. Cada desafio concluído com sucesso concede pontos astrais. Quanto maior o nível do Palácio Astral desafiado, mais pontos você receberá.
2. O título do Palácio Astral obtido na troca é válido por um mês. Quem já possui o título pode renovar sua duração por mais um mês.
3. A troca ou renovação do título custa 450 pontos astrais.`
		ctx.Connection.SendCallback("a", guide)
	case "boss_extra_reward":
		ctx.Connection.SendCallback("onSystemSay", "Resgate sua recompensa no Canal 3.")
	case "boss_world_info":
		info := `1. Participe do evento Chefe Mundial às terças, quintas e sábados, das 14h30 às 15h.
2. Somente jogadores de nível 50 ou superior podem participar.
3. Se morrer durante o evento, não haverá penalidade e HP e MP serão restaurados automaticamente.
4. Cada batalha concluída concede experiência e pontos de batalha. O sistema classificará cada família com base no dano causado por seus jogadores. Quanto maior o dano ao chefe, melhores serão as recompensas. Os jogadores em 1º, 2º e 3º lugares receberão prêmios especiais.
5. Se estiver offline durante a distribuição das recompensas, procure-me no Canal 3 para resgatá-las posteriormente!`
		ctx.Connection.SendCallback("a", info)
	case "view_quest_937":
		ctx.Connection.SendCallback("onNpcMsg", 937, "Ouvi dizer que os guardas da Cidade de Quangu recebem um ótimo salário.")
	case "exchange_250", "exchange_25":
		ctx.Connection.SendCallback("onNpcMsg", 937, "Este recurso ainda está em desenvolvimento.")
	case "view_spirit_points":
		char, err := h.charService.GetByID(ctx.Context, characterID)
		if err != nil {
			h.logger.Warn("Failed to load character spirituality", zap.Int64("character_id", characterID), zap.Error(err))
			ctx.Connection.SendCallback("a", "Não foi possível consultar seus pontos de Cultivo Espiritual.")
			return nil, nil
		}
		points, parseErr := strconv.ParseInt(strings.TrimSpace(char.Spirituality), 10, 64)
		if parseErr != nil || points < 0 {
			points = 0
		}
		ctx.Connection.SendCallback("a", fmt.Sprintf("Pontos de Cultivo Espiritual: %d", points))
	case "quest_spirit_929":
		h.startSpiritualityLoop(ctx, characterID)
	case "auto_spirit_929":
		ctx.Connection.SendCallback("onNpcMsg", 929, "O modo automático de Cultivo Espiritual ainda não está disponível.")
	case "hlvt_start":
		if err := h.teleportToMap(ctx, characterID, 79); err != nil {
			return nil, err
		}
	case "hlvt_prev_progress":
		ctx.Connection.SendCallback("onSystemSay", "O próximo andar ainda não foi aberto. Volte mais tarde.")
	case "hlvt_max_possible":
		ctx.Connection.SendCallback("a", "Progresso do desafio em grupo: andar 12")
	case "hlvt_max_cleared":
		ctx.Connection.SendCallback("a", "Progresso do desafio: andar 11")
	case "hlvt_daily_reward":
		ctx.Connection.SendCallback("onNpcMsg", 2309, "Você já recebeu a recompensa de hoje.")
	case "hlvt_goto_dong_huyen":
		if err := h.teleportToMap(ctx, characterID, 9); err != nil {
			return nil, err
		}
	case "hlvt_goto_quyen_co":
		if err := h.teleportToMap(ctx, characterID, 30); err != nil {
			return nil, err
		}
	case "hlvt_one_floor_left":
		ctx.Connection.SendCallback("onSystemSay", "Ainda falta mais um andar!")
	case "hlvt_kick_out":
		ctx.Connection.SendCallback("onNpcMsg", 2301, "Este recurso ainda está em desenvolvimento.")
	case "hlvt_boss_current_info":
		ctx.Connection.SendCallback("a", "Andar do chefe do desafio em grupo: 1")
	case "hlvt_continue":
		ctx.Connection.SendCallback("onNpcMsg", 2301, "Este recurso ainda está em desenvolvimento.")
	case "hlvt_explore_more":
		ctx.Connection.SendCallback("onNpcMsg", 2293, "Este recurso ainda está em desenvolvimento.")
	default:
		h.logger.Warn("Unknown NPC script function", zap.String("func_id", funcID))
	}

	return nil, nil
}

func (h *Handler) teleportToMap(ctx *rtmp.RPCContext, characterID int64, mapID int) error {
	safeX, safeY := h.sceneService.GetSafePoint(mapID)

	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil {
		return err
	}

	oldRoomID, _ := ctx.Connection.GetSceneInfo()
	channelID := ctx.Connection.GetChannelID()

	if oldRoomID != 0 && oldRoomID != mapID {
		h.sceneManager.BroadcastToConnectionScene(ctx.Connection, channelID, oldRoomID, ctx.ConnID, "onCharLeaveScene", characterID)
		ctx.Connection.SetSceneInfo(mapID, characterID)
		h.sceneManager.MoveToScene(channelID, oldRoomID, mapID, ctx.Connection)
	} else if oldRoomID == 0 {
		ctx.Connection.SetSceneInfo(mapID, characterID)
		h.sceneManager.AddToScene(channelID, mapID, ctx.Connection)
	}

	if err := h.charService.UpdatePosition(ctx.Context, characterID, character.Position{MapID: mapID, X: safeX, Y: safeY}); err != nil {
		h.logger.Error("Failed to update position", zap.Error(err))
	}
	_ = rtmputils.UpsertSocialPresence(ctx.Context, h.presenceStore, characterID, char.Name, mapID, safeX, safeY, channelID)
	if err := h.sendSceneResetCallbacks(ctx.Connection); err != nil {
		h.logger.Error("Failed to send scene reset callbacks", zap.Error(err))
	}
	ctx.Connection.ResetSceneEntryRateLimits()

	if err := ctx.Connection.SendCallback("onSceneEnter", mapID, safeX, safeY, -1); err != nil {
		h.logger.Error("Failed to send onSceneEnter callback", zap.Error(err))
	}

	h.scenePopulationDeps().PushOnCreateChars(ctx.Context, ctx.Connection, channelID, mapID, characterID)

	if oldRoomID != 0 && oldRoomID != mapID {
		char.MapID = mapID
		char.PosX = safeX
		char.PosY = safeY
		playerData := h.sceneService.GetCharacterForClient(char)
		h.sceneManager.BroadcastToConnectionScene(ctx.Connection, channelID, mapID, ctx.ConnID, "onScenePlayerEntered", playerData)

		h.groupTransportDeps().FollowLeaderToMap(ctx.Context, characterID, oldRoomID, mapID, safeX, safeY)
	}
	return nil
}
