# Auditoria funcional — autenticação, linhas e seleção de personagem

**Data:** 2026-11-29  
**Base:** `main`, commit `c9649415fd89f36d0c31a9cf98696b384cf94246`  
**Fontes:** payload ActionScript exportado, `internal/infrastructure/rtmp/connection_handler.go`, handlers de autenticação e callbacks.

## Escopo e resultado

Esta etapa aprofunda somente o fluxo crítico de entrada no jogo: conexão global, autenticação por token Sirius, conexão de linha/cena e seleção de personagem. É uma revisão estática de código; não equivale a teste de sessão real no navegador/Ruffle.

## 1. Conexão global — contrato compatível

O cliente `LoginCanvas.as` envia:

```actionscript
_core.global.connect(
  GamePredef.SERVER_ADD_GLOBAL,
  ["G", _core.user, _core.pass, _core.time, _core.by_session,
   MD5.hash((GamePredef.msg_button + GamePredef.msg_chanel))]
);
```

O backend `parseCredentials` lê os seis campos da matriz AMF e `handleGlobalConnect` encaminha os mesmos seis valores para `onConnectAuth`. O handler consulta `args[4]` como `bySession`; quando é `sirius_token`, valida `args[2]` como token de sessão com `ValidateSession`.

**Resultado:** a ordem dos seis parâmetros do login global corresponde ao parser e ao handler. A validação por token está implementada no caminho global, desde que o bridge do portal realmente defina `_core.by_session = "sirius_token"` e coloque o token em `_core.pass`.

## 2. Callback `updateAccount` — comportamento observado

O backend envia `updateAccount` após autenticação global. No cliente, `CallBackGlobal.updateAccount` só altera `_core.user` e `_core.pass` quando `_core.by_session == "sdo"`.

Para `sirius_token`, o callback é ignorado pelo cliente. Isso é coerente com preservar o token fornecido pelo portal, e não é, isoladamente, uma falha de autenticação. No entanto, o backend atualmente preenche o campo `password` do callback com o identificador interno da sessão no caminho de token. Como o cliente ignora esse callback para `sirius_token`, não há evidência de que isso cause a mensagem de expiração; convém evitar depender desse valor em qualquer fluxo futuro.

## 3. Conexão de linha/cena — contrato compatível

O cliente usa dois formatos relevantes:

- Entrada de linha: `["L", user, pass, time, by_session, lineID]`
- Troca de linha mantendo personagem: `["C", user, pass, time, by_session, lineID, characterID]`

O backend `parseSceneCredentials` interpreta os índices 0–6 na mesma ordem. `handleSceneConnect` então chama `onConnectAuth` com os cinco primeiros campos e um sexto campo vazio. O token continua no índice 2 e o marcador `sirius_token` no índice 4, portanto o handler de autenticação pode validar a mesma sessão.

**Resultado:** ordem dos parâmetros L/C compatível no código inspecionado. O modo C também dispara seleção automática do personagem após 500 ms.

## 4. Seleção e criação de personagem

| Operação do cliente | Handler/registro Go encontrado | Resultado estático |
|---|---|---|
| `chooseCharactor(characterID)` | `auth.Handler.ChooseCharacter` | Registrado; aceita um ID numérico |
| `newChar({name, gender, classId, ...})` | `auth.Handler.NewChar` | Registrado; exige mapa, nome e classe 1–6 |
| `backToCharSelect()` | `auth.Handler.BackToCharSelect` | Registrado |
| `changeLine(lineID)` | `auth.Handler.ChangeLine` | Registrado |
| `restoreChar(guid, cid)` | Nenhum `.Register("restoreChar")` encontrado no scan | Candidato a funcionalidade ausente/legada; confirmar fluxo e aliases |
| `startDeleteChar(cid, md5(password))` | Nenhum `.Register("startDeleteChar")` encontrado no scan | Candidato a funcionalidade ausente/legada; confirmar fluxo e aliases |
| `sceneLogin(...)` | `scene.Handler.SceneLogin` | Registrado |

O fluxo de seleção chama `chooseCharactor(int(cid))`. O servidor converte o primeiro argumento em ID, valida a conta da sessão, seleciona o personagem e envia callbacks como `onReadCharData`, `onChooseCharactor` e `updateUserBar`.

## 5. Pontos que ainda precisam de validação funcional

1. **Bridge do portal:** inspecionar o `play.html` e confirmar em runtime que o token é atribuído a `_core.pass` e o marcador a `_core.by_session` antes da conexão global e permanece disponível na conexão de linha.
2. **Callback global:** confirmar com uma sessão de teste que `updateAccount` ignorado no modo `sirius_token` não é seguido por código cliente que sobrescreva ou limpe credenciais.
3. **Callback de conexão de cena:** confirmar que `onLogin({id:"0", lv:"0"})` corresponde ao callback esperado pelo cliente no estágio de conexão; a revisão estática não prova a sequência de tela.
4. **Seleção após L:** verificar se o cliente recebe `onIcl`, exibe a lista e envia `chooseCharactor`; em modo C, verificar seleção automática e evitar seleção duplicada.
5. **Exclusão/restauração:** confirmar se `restoreChar` e `startDeleteChar` são suportados por alias/dispatcher alternativo ou se realmente faltam no backend.

## 6. Conclusão

- **Confirmado por inspeção:** os layouts dos argumentos globais e de linha/cena correspondem aos parsers Go; o caminho `sirius_token` está presente no handler global e pode ser reutilizado na autenticação de linha.
- **Registrado:** `chooseCharactor`, `newChar`, `backToCharSelect`, `changeLine` e `sceneLogin`.
- **Candidatos que merecem investigação:** `restoreChar` e `startDeleteChar`.
- **Não confirmado:** login ponta a ponta pelo Ruffle/navegador, pois ainda falta uma captura de sessão RTMP real e os callbacks observados em runtime.

Nenhum código de produção foi alterado nesta etapa. O próximo passo seguro é acrescentar testes de contrato para os arrays de credenciais global/L/C e testes de handler para token, seleção e callbacks, antes de qualquer alteração no transporte.
