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

## Extração binária concluída (GitHub Actions)

Em 2026-11-30, a execução [#46384916572](https://github.com/MagicSirius/magic-campus-sirius/actions/runs/46384916572) terminou com sucesso. O workflow existente foi reutilizado em uma branch de inspeção, sem modificar o SWF publicado.

- O pacote de jogo de 16.706.401 bytes foi decodificado pela rotina XOR do `DisplayLoader`.
- O JPEXS/FFDec exportou os scripts do SWF principal.
- O ActionScript compilado contém `com/qeedoo/ui/view/compDragable/AwakenPanel.as`.
- A extração confirma no SWF compilado os mesmos valores: `NODE=11`, `NODE_MAX=7`, `IMAGE_BASE=4130220002000`, `OFFSET_LIGHT=1`, `OFFSET_GRAY=2` e `SWF_BASE=2080130102000`.
- A rotina compilada `updateUI()` escolhe `ResManager.getIconUrl(IMAGE_BASE + senseIndex*10 + offset)`, com offset iluminado quando `awakenLevel >= senseIndex*11`.
- `onAwakening()` atualiza o nível recebido e chama `updateView()` em caso de sucesso.
- `updateSwf()` seleciona um dos sete recursos centrais e o quadro de animação conforme o nível.

Artefato completo da extração: [gameloaders-and-game-payload-audit](https://github.com/MagicSirius/magic-campus-sirius/actions/runs/46384916572).

## Diagnóstico após inspeção do SWF compilado

A extração confirmou que a lógica compilada de atualização visual corresponde à lógica já decompilada no repositório. Não há evidência suficiente para concluir que a falha está no cálculo de nível ou na ausência do callback. O próximo alvo é validar os recursos reais retornados por `ResManager.getIconUrl` para os 14 IDs (sete estados iluminados e sete apagados) e os sete SWFs de cena `SWF_BASE + 1..7`, bem como os seus quadros. Esses recursos são resolvidos dinamicamente e não estão embutidos no `GameLoaders.swf` principal; por isso, a inspeção do script isoladamente não revela se os IDs/frames estão corretos.

Nenhuma alteração no ActionScript ou nos SWFs foi feita. Nenhum deploy foi realizado. A correção visual permanece pendente até que os recursos externos sejam extraídos e comparados com os estados esperados.

## Verificação dos 21 recursos solicitados pelo Despertar

A partir das funções `UrlUtil.getUrl`, `ResManager.getIconUrlNoHash`, `ResManager.getResUrlNoHash` e `ResManager.hash`, os caminhos canônicos foram reconstruídos e comparados com os nomes MD5 presentes em `frontend/s/res/`.

### 14 imagens dos indicadores

Os 14 arquivos existem no pacote publicado:
- Iluminados: `icon/ui/UI_GLOBAL_002011.png`, `002021.png`, `002031.png`, `002041.png`, `002051.png`, `002061.png`, `002071.png`.
- Apagados: `icon/ui/UI_GLOBAL_002012.png`, `002022.png`, `002032.png`, `002042.png`, `002052.png`, `002062.png`, `002072.png`.

Todos os 14 hashes MD5 correspondentes foram encontrados em `frontend/s/res/`. Portanto, não há evidência de ausência desses ícones no pacote do cliente.

### 7 cenas SWF da constelação

O código solicita `ResManager.getResUrl(SWF_BASE + _selectScene)`, onde `SWF_BASE=2080130102000` e `_selectScene` varia de 1 a 7. Os caminhos canônicos são:
- `resource/ui/UI_102001.swf`
- `resource/ui/UI_102002.swf`
- `resource/ui/UI_102003.swf`
- `resource/ui/UI_102004.swf`
- `resource/ui/UI_102005.swf`
- `resource/ui/UI_102006.swf`
- `resource/ui/UI_102007.swf`

Os sete hashes MD5 esperados não foram encontrados na árvore `frontend/s/res/`. Isso é uma evidência concreta de que as cenas SWF da constelação estão ausentes do pacote atualmente versionado. Essa ausência é compatível com a falha de atualização visual da bolinha na constelação: os ícones de cada sentido estão disponíveis, mas a animação/cena central que representa o progresso por sentimento não está no conjunto de recursos publicado.

### Ação recomendada

Recuperar esses sete arquivos SWF do pacote original/Luthebao ou de uma cópia de recursos íntegra, validar seus frames 0/1..11 e adicionar os recursos ausentes com os hashes esperados. Não substituir o SWF principal nem alterar a lógica de nível sem validar as sete cenas. Após recuperar, executar teste de todos os níveis de fronteira 0, 1, 10, 11, 12 ... 77.

**Conclusão atual:** causa mais provável e verificável para a bolinha da constelação não acender é ausência dos sete arquivos externos de cena SWF no pacote publicado. Os 14 ícones individuais estão presentes. A correção ainda depende de recuperar os sete SWFs originais; nenhum recurso foi inventado ou criado e nenhum deploy foi realizado.
