# Aventura Secreta — ajuda entre jogadores, liberação de penalidades e auto-play

Status: auditoria do protocolo ActionScript descompilado e dos handlers atualmente registrados. Documentação somente; nenhum RPC de gameplay foi implementado.

## 1. Confirmação do merge anterior

A PR #512 foi integrada à `main` pelo commit `9629f9fcefb25d4fb0b1a54b6392a056946e9539`.

## 2. Ajuda entre jogadores: fluxo cliente confirmado

O painel usa estes RPCs:
- `getFriendOnlList()`: carrega a lista de amigos online para a grade de ajuda.
- `STHForHelp(helperCharacterId, requesterCharacterId)`: o jogador imobilizado pede ajuda a um amigo.
- `STHCancelTrip(requesterCharacterId, accepted, helperCharacterId)`: o amigo responde sim/não ao pedido.
- `friendSecTreaHuntJiechu()`: o jogador que recebeu a ajuda confirma/atualiza a liberação na própria sessão.

Comportamento observado:
1. O painel só carrega a lista de amigos quando a área de ajuda é aberta.
2. O cliente impede pedir ajuda quando `canPlay=true` (não há penalidade ativa).
3. O cliente mantém um cooldown local por par solicitante/amigo em `CALL_HELP_DIC` / `CALL_HELP_INTERVAL`.
4. O amigo recebe uma confirmação sim/não.
5. A resposta envia o ID do personagem solicitante, a decisão e o ID do amigo que respondeu.
6. Depois da mensagem local de liberação, o cliente chama `friendSecTreaHuntJiechu()`.

Limite: o cooldown observado é local, não constitui proteção de servidor. O servidor deve validar amizade, online/presença, alvo, penalidade ativa, prazo, consentimento, duplicidade, spam e autorização do personagem que responde. Não confiar no ID de helper/requester sem derivá-lo da sessão autenticada e verificar a relação.

## 3. Liberação com Ouro

O fluxo de interface é:
1. `getTreaHuntJiechuGold()` consulta o preço.
2. O servidor responde com `onGoldJiechu(goldNum)`.
3. O cliente mostra confirmação de gasto.
4. Se o jogador ainda estiver imobilizado e confirmar, chama `SecTreaHuntGoldJiechu()`.

O cliente não envia preço na confirmação. Isso é positivo para a autoridade do servidor, mas ainda é necessário validar saldo, preço vigente, tipo e prazo da penalidade, e estado atual sob lock/transação. A cobrança e a remoção do efeito precisam ser atômicas. Não há valor de preço confiável recuperado nesta auditoria.

## 4. Auto-play: fluxo cliente confirmado

A classe `SecretTreasureHuntAutoPlay.as` expõe:
- `autoPlaySecretTreasureHunt(count)`: iniciar;
- `stopAutoPlaySecretTreasureHunt()`: parar;
- `autoSecretTeasureHuntComplete()`: solicitar conclusão por tempo;
- `getSecretTreasureHuntLiJiGold()`: consultar preço de conclusão imediata;
- `AutoPlaySecretTreasureHuntLiJi()`: confirmar conclusão imediata.

Outros callbacks:
- `onSetSecTreaHuntAutoPlay(bool)`: atualiza o estado visual ligado/desligado;
- `onSecTreaHuntAutoPlay(steps)`: cliente decrementa localmente o dado normal e a quantidade restante e anima o movimento;
- `onSetSecTreaHuntPlayStop(type, value)`: apresenta o evento da casa no log da janela.

A UI permite solicitar de 1 a 10.000 movimentos, mas o cliente também compara a quantidade com o saldo normal exibido. Isso não é um limite confiável para o servidor. O servidor deve validar quantidade, dados disponíveis, estado imobilizado, evento aberto, personagem, concorrência e saldo atualizado.

O contador local começa em 120 segundos e chama `autoSecretTeasureHuntComplete()` quando chega a zero. Não é prova de deadline do servidor. O botão de acelerar consulta um preço e pede confirmação antes de chamar a operação de conclusão imediata. Não foi recuperado o preço, fórmula, nem a semântica exata da conclusão (resolver movimentos restantes, parar e liquidar parcialmente ou concluir a rodada).

## 5. Matriz de operações e lacunas no Sirius

A auditoria do repositório e da lista de handlers confirma que as operações de movimento, ajuda, liberação, compra, auto-play, conclusão e resgate por Ouro continuam sem handlers funcionais. A exceção é a compatibilidade do gate `sthPlayIsInGroup`, que deliberadamente permanece fechado, e o estado inicial/persistência já existente.

| Operação | Contrato cliente | Estado funcional no servidor |
|---|---|---|
| `getFriendOnlList` | Lista de amigos online | Ausente |
| `STHForHelp` | helper ID, requester ID | Ausente |
| `STHCancelTrip` | requester ID, sim/não, helper ID | Ausente |
| `friendSecTreaHuntJiechu` | confirmação de liberação | Ausente |
| `getTreaHuntJiechuGold` | consultar preço | Ausente |
| `SecTreaHuntGoldJiechu` | cobrar e liberar | Ausente |
| `autoPlaySecretTreasureHunt` | quantidade de movimentos | Ausente |
| `stopAutoPlaySecretTreasureHunt` | parar | Ausente |
| `autoSecretTeasureHuntComplete` | completar job temporizado | Ausente |
| `getSecretTreasureHuntLiJiGold` | consultar preço | Ausente |
| `AutoPlaySecretTreasureHuntLiJi` | concluir imediatamente | Ausente |

## 6. Requisitos de segurança e consistência

Ajuda entre jogadores:
- derivar o solicitante da sessão, não confiar em IDs arbitrários;
- validar vínculo de amizade e elegibilidade no servidor;
- usar pedido com ID único, expiração, estado pending/accepted/declined/expired;
- aceitar uma única resposta e impedir replay;
- impedir que um terceiro libere a penalidade de personagem diferente;
- notificar as duas sessões somente depois do commit.

Liberação com Ouro:
- consultar preço atual no servidor;
- validar penalidade ainda ativa e saldo suficiente;
- debitar e remover penalidade na mesma transação;
- rejeitar replay e concorrência;
- emitir atualização de estado após commit.

Auto-play:
- persistir job, quantidade solicitada/restante, estado, deadline e movimento atual;
- executar cada movimento através do mesmo serviço autoritativo do movimento manual;
- processar uma única casa por movimento, de forma idempotente;
- parar em batalha, armadilha, falta de dados, fim de rodada, cancelamento ou deadline, conforme regras recuperadas;
- recuperar estado após reconexão/reinício sem repetir consumo ou prêmio;
- calcular qualquer aceleração no servidor e cobrar atomicamente;
- nunca aceitar contadores ou resultados enviados pelo cliente como autoridade.

## 7. Próximo passo

Antes de implementar essas operações, recuperar a regra de amizade/ajuda e o estado de penalidade de uma fonte original do servidor ou trace válido. Em paralelo, pode-se projetar a máquina de estados e testes sem ligar os RPCs. Os preços de liberação/aceleração, duração real, limites de pedidos e semântica de auto-play ainda não estão comprovados.

## Escopo

Documentação do protocolo e inventário de handlers. Nenhum handler, migration, débito de Ouro, pedido de ajuda, job de auto-play, dado, recompensa, gate ou configuração de produção foi modificado. O evento continua fechado.
