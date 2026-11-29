# Auditoria de callbacks — seleção de personagem até entrada no mapa

**Data:** 2026-11-29  
**Base:** `main` após o merge da PR #22  
**Escopo:** callbacks de lista de personagens, seleção, criação do jogador na cena e inicialização de entidades do mapa.

## Resumo

A inspeção estática encontrou correspondência entre os principais callbacks enviados pelo backend e os nomes usados pelo cliente. O backend também possui um teste que verifica a ordem inicial dos callbacks de entrada na cena. Isso é evidência de compatibilidade estrutural, não prova de uma sessão Flash/Ruffle funcional.

## 1. Lista de personagens

Fluxo identificado:
1. O cliente solicita `getLineInfo` ou `sendCharList`.
2. `auth.Handler.GetLineInfo` chama `sendCharacterListCallback` e retorna a lista de linhas.
3. `sendCharacterListCallback` carrega os personagens da conta e envia `onIcl(charList)`.
4. O backend também usa `onIcl` ao retornar à tela de seleção.

O nome `onIcl` é emitido no backend. Como `CallBackGlobal` e `CallBack` são classes dinâmicas/Proxy, a resolução do callback pode ocorrer dinamicamente; uma busca simples por uma função pública chamada literalmente `onIcl` no arquivo principal não é prova de ausência no cliente.

## 2. Seleção de personagem

O cliente `CharSelectCanvas.onLogin()` chama:

```actionscript
_core.remote.chooseCharactor(int(selectedChar.cid));
```

O backend registra `chooseCharactor`. Após validar a sessão, selecionar o personagem e associar o ID à conexão, o fluxo de callback em `login_callbacks.go` envia, nesta ordem:
1. `onReadCharData(false)`
2. `onChooseCharactor(payload)`
3. `updateUserBar(settings)`
4. callbacks adicionais de buffs/estado, temporizadores e preferências.

A sequência de callbacks está implementada; a semântica de cada campo do payload ainda precisa de comparação integral com os consumidores ActionScript e de captura AMF real.

## 3. Entrada na cena

No cliente, `GameScene.sceneLogin(mapID, ...)` inicializa os dados do mapa, chama `enterScene`, cria itens estáticos e solicita:
- `createNpcs()`
- `createBoss()`
- `createChars()`
- `createGuildBuildings()`

No servidor, `scene.Handler.SceneLogin`:
1. carrega o personagem autenticado;
2. associa conexão, canal, mapa e personagem;
3. envia `onSceneLogin(mapID, mapID)`;
4. envia `onMountOff`;
5. envia `onClearWbView(true)`;
6. envia `onCreateCharactor(playerData)`;
7. anuncia a entrada aos demais jogadores.

O teste existente `TestSceneLogin_EmitsSceneLoginCallbackChain` valida a ordem dos quatro primeiros callbacks da cena: `onSceneLogin`, `onMountOff`, `onClearWbView`, `onCreateCharactor`.

## 4. População do mapa

O backend implementa os handlers `CreateNpcs`, `CreateBoss` e `CreateChars`, que respondem com `onCreateNpcs`, `onCreateBoss` e `onCreateChars`. Há testes existentes para os callbacks de NPCs/bosses e para a ordem da cadeia inicial de `SceneLogin`.

## 5. Itens que ainda exigem validação

1. **Payload de personagem:** comparar todas as chaves/tipos de `buildOnChooseCharactorPayload` e `GetCharacterForClient` com as leituras no cliente (incluindo atributos, equipamento, moedas, mascote e posição).
2. **Callback `onIcl`:** conferir a estrutura de cada registro da lista de personagens e estados de personagem excluído/indisponível.
3. **Callback dinâmico:** confirmar em runtime que o Proxy ActionScript despacha os nomes recebidos por AMF para os métodos/callbacks esperados.
4. **`createGuildBuildings`:** o cliente solicita esse RPC ao entrar no mapa; verificar a existência de registro e handler no backend antes de classificar como ausente.
5. **Entrada real:** obter log/captura de uma sessão de teste do Ruffle/browser com a sequência global → linha → seleção → sceneLogin → callbacks de mapa.

## Conclusão

- **Confirmado no código:** envio de `onIcl`, seleção por `chooseCharactor`, sequência de callbacks de personagem, `SceneLogin` e callbacks de cena.
- **Confirmado por teste existente:** ordem dos callbacks `onSceneLogin`, `onMountOff`, `onClearWbView`, `onCreateCharactor`.
- **Implementado no backend:** handlers de população de NPCs, bosses e personagens próximos.
- **Ainda não confirmado:** compatibilidade completa dos payloads e funcionamento ponta a ponta no Flash/Ruffle.

Nenhuma alteração funcional foi feita no cliente, backend ou Railway nesta etapa.
