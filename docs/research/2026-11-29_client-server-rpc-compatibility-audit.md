# Auditoria inicial — compatibilidade RPC cliente × servidor

**Data da inspeção:** 2026-11-29  
**Base analisada:** branch `main` do repositório `MagicSirius/magic-campus-sirius`  
**Escopo desta entrega:** inspeção dirigida dos pontos centrais do cliente recuperado e dos registradores Go de handlers. Este documento é uma linha de base; não declara cobertura integral dos 864 arquivos ActionScript.

## 1. Arquitetura confirmada

O cliente Flash mantém dois objetos RPC distintos, `global` e `remote`, ambos baseados em `RemoteObj`/ `NetConnection` com AMF0. O fluxo documentado no projeto separa autenticação/lista de canais (global) do jogo/cena (remote).

O servidor implementa o mesmo desenho de entrada em `internal/infrastructure/rtmp/connection_handler.go`:
- `handleGlobalConnect` interpreta os argumentos globais e despacha `onConnectAuth`;
- `handleSceneConnect` interpreta os argumentos da conexão de cena e despacha `onConnectAuth`;
- a conexão global envia o fluxo de lista de canais; a conexão de cena envia `onIcl` após autenticação.

O parser global aceita seis campos no array de credenciais, incluindo hash. O parser de cena aceita os campos de linha e personagem em posições adicionais; o fluxo atual de autenticação de cena encaminha cinco campos ao handler e um campo vazio no lugar do hash. Isso corresponde à separação de payloads descrita em `docs/memory/login-auth-flow.md`, mas precisa ser validado com captura real do cliente no navegador.

## 2. Chamadas observadas nos pontos centrais do cliente

Fontes inspecionadas: `docs/client/system/Core.as`, `docs/client/system/CallBackGlobal.as`, `docs/client/logic/GameScene.as`, `docs/client/logic/Battle.as`, `docs/client/object/Player.as` e `docs/client/config/RPCConfig.as`.

| Método observado | Uso identificado | Registro/implementação no servidor |
|---|---|---|
| `chooseCharactor` | Seleção de personagem após entrada no mundo | Registrado em auth |
| `getTodayOnlineTime` | Consulta de tempo online | Registrado em auth/activity |
| `uif` | Atualização de configuração de interface | Registrado em auth |
| `saveGuideLog` | Persistência do progresso do guia | Registrado em auth |
| `getShopConfig` | Configuração da loja | Registrado em shop |
| `getLimitShopConfig` | Loja limitada | Registrado em shop |
| `getRemainShopConfig` | Itens restantes da loja | Registrado em shop |
| `getDailyOnlineAct` | Atividade diária online | **Candidato a lacuna:** não apareceu no registrador de activity consultado; buscar em todos os registradores e aliases antes de classificar como ausente |
| `cancelPetFollow` | Cancelar acompanhamento do mascote | **Candidato a lacuna:** não apareceu no registrador de pet consultado; verificar outros registradores/aliases |
| `checkLimitWingEffect` | Verificação de efeito de asa | Registrado em item |
| `initMagicCrystalData` | Inicialização de cristal mágico | Registrado em magiccrystal |
| `createNpcs`, `createBoss`, `createChars` | Construção de entidades da cena | Registrados em scene |
| `createGuildBuildings` | Construção visual de edifícios da guilda | **Candidato a lacuna:** não apareceu no registrador de scene consultado; verificar se é callback local ou RPC |
| `battleUpdateCmd` | Atualização de comando de batalha | Registrado em combat |
| `udcp`, `udcr` | Atualizações frequentes de estado/movimento | Registrados em scene |

**Observação:** chamadas feitas pela sintaxe dinâmica de `Proxy` (por exemplo, `remote.nomeDoMetodo(...)`) podem não aparecer como strings em uma busca simples. Por isso, a tabela acima não é a lista completa de RPCs do cliente.

## 3. Contrato de autenticação e callbacks

O código atual em `internal/presentation/rtmp/handlers/auth/login.go`:
- valida o marcador explícito `bySession == "sirius_token"` para tokens emitidos pelo site;
- valida o token por `authService.ValidateSession`;
- associa sessão e conta à conexão;
- envia `updateAccount` na conexão global ou `onLogin` na conexão de cena.

O envio de callbacks está em `login_callbacks.go`. A seleção de personagem envia `onReadCharData`, `onChooseCharactor`, `updateUserBar` e callbacks adicionais de estado. O contrato de lista de personagens usa `onIcl` (não `onCharList`), conforme documentado no projeto.

## 4. Inconsistências/candidatos priorizados

1. **`getDailyOnlineAct`:** chamada explícita em `Core.as`; não consta no registrador `activity/handler.go` inspecionado. Confirmar busca global por alias/registro antes de criar handler.
2. **`cancelPetFollow`:** chamada explícita em `Core.as`; não consta no registrador `pet/handler.go` inspecionado. Confirmar se o comportamento é local, legado ou RPC omitido.
3. **`createGuildBuildings`:** chamada no código de cena/jogador; não consta no registrador `scene/handler.go` inspecionado. Verificar se é RPC, callback ou nome legado.
4. **Token do portal:** validar com uma sessão de teste a sequência real global → lista de canais → conexão de cena → seleção de personagem. Não alterar a lógica de senha/token até obter essa captura.
5. **AMF0 e parâmetros:** criar testes de contrato para tipos AMF (Array/ECMAArray/Number/String), número de argumentos e ordem dos campos de autenticação global e de cena.

## 5. O que já está confirmado

- O cliente e o backend usam o modelo de duas conexões global/cena.
- O backend configura e despacha os pontos centrais de autenticação.
- Os principais métodos de seleção de personagem, loja, cena, combate, item e mascote possuem registradores identificáveis.
- Há pelo menos três chamadas do cliente que exigem investigação adicional antes de serem classificadas como ausentes.

## 6. Limitações e próximo lote

Esta entrega não é ainda uma matriz exaustiva de todos os métodos dos 864 scripts. A busca automática por código do GitHub não retornou resultados confiáveis para símbolos ActionScript; a inspeção precisa continuar por extração local do artefato completo e análise sintática das chamadas dinâmicas de `RemoteObj`.

Próximo lote:
1. indexar todos os 864 scripts exportados localmente;
2. extrair chamadas de `remote`/ `global` incluindo chamadas dinâmicas;
3. coletar todos os `Register` e aliases Go do servidor;
4. comparar conjuntos e classificar cada método como implementado, alias, callback/local, ausente ou incompatível;
5. gerar testes de contrato apenas para incompatibilidades comprovadas.

Nenhuma alteração de protocolo ou de produção foi feita nesta auditoria.
