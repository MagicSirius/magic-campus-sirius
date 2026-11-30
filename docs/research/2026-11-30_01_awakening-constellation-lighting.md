# Despertar — investigação da iluminação da constelação

Data: 2026-11-30
Escopo: indicador visual dos sete sentimentos no cliente Flash.

## Fontes verificadas

- `docs/client/view/view/compDragable/AwakenPanel.as`
- `internal/application/awaken/gacha.go`
- `internal/application/awaken/service.go`
- `internal/presentation/rtmp/handlers/awaken/handler.go`
- `docs/client/predef/GamePredef.as`

## Fluxo confirmado

1. O botão do cliente chama o RPC `awakening` (`AwakenPanel.as:976-981`).
2. O handler chama `Service.Awaken` e devolve o mapa de resposta (`handler.go:39-50`).
3. Em caso de sucesso, o servidor incrementa `AwakenLevel`, concede pontos e responde com `success`, `awakenLevel` e `awakenPoint` (`gacha.go:194-212`).
4. O cliente recebe a resposta em `onAwakening`; em sucesso, atualiza `_core.player.awakenLevel` e chama `updateView()` (`AwakenPanel.as:1097-1132`).
5. `updateView()` chama `updateUI()` (`AwakenPanel.as:611-682`).
6. `updateUI()` percorre os sete indicadores e escolhe o recurso iluminado ou cinza usando a condição `awakenLevel >= senseIndex * 11` (`AwakenPanel.as:714-754`).
7. O SWF central da constelação é atualizado separadamente por `updateSwf()`, com `stepIndex` e `selectSense` derivados de `awakenLevel` (`AwakenPanel.as:1497-1566`).

## Constantes observadas

- `NODE = 11`
- `NODE_MAX = 7`
- `IMAGE_BASE = 4130220002000`
- `OFFSET_LIGHT = 1`
- `OFFSET_GRAY = 2`
- `SWF_BASE = 2080130102000`
- `AWAKEN_EDGE = 77` em `GamePredef.as`

A regra atual de imagem é: para o indicador de índice 1 a 7, iluminar quando o nível de Despertar for pelo menos 11, 22, 33, 44, 55, 66 ou 77, respectivamente.

## Conclusão e limite da investigação

O fluxo de resposta do servidor já entrega o novo nível e o cliente chama a rotina que atualiza os indicadores após sucesso. Portanto, a leitura estática não demonstra que falte um evento de atualização no servidor. O problema pode estar na correspondência entre os recursos de imagem e seus IDs, nos quadros/recursos do SWF central, ou na semântica exata do que o jogo considera “sentimento ativado”. Não é seguro escolher uma dessas causas sem inspecionar os recursos binários.

O repositório tem ActionScript decompilado em `docs/client`, mas não tem projeto-fonte `.fla`, `.xfl` ou configuração de compilação Flash. A tentativa de ler o blob binário do `frontend/s/sv/GameLoaders.swf` pelo conector de texto falha porque o conteúdo não é UTF-8. Nenhum binário foi alterado e nenhum deploy visual foi feito.

## Próxima ação técnica segura

Obter uma cópia binária do SWF/recursos por um canal que preserve os bytes, executar extração/decompilação local (por exemplo, JPEXS/FFDec), identificar os símbolos/frames associados aos IDs `4130220002xxx` e `2080130102xxx`, e validar a correspondência dos sete estados com o nível do personagem. Depois, reconstruir apenas o recurso afetado e testar numa cópia isolada antes de substituir o cliente publicado.

## Estado da correção

- Incremento de probabilidade em +5 pontos por falha: implementação de servidor já integrada anteriormente.
- Iluminação visual dos sentimentos: causa exata ainda não comprovada; correção do cliente pendente de inspeção binária e validação.
- Deploy visual: não realizado.
