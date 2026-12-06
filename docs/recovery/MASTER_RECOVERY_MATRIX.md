# Magic Campus Sirius — Matriz Central de Recuperação

**Data de consolidação:** 2026-12-06  
**Escopo:** inventário documental e reconciliação inicial entre cliente Flash, handlers Go, serviços, tabelas e notas de pesquisa.  
**Tipo de alteração:** somente documentação. Nenhum código de jogo, migration, dado de Supabase ou configuração Railway foi alterado por esta consolidação.

> **Regra de evidência:** existência de tabela, tela ou RPC no cliente não comprova funcionalidade operacional. Cada item deve ser classificado separadamente como: catálogo encontrado, handler registrado, serviço implementado, persistência confirmada, teste automatizado e validação dentro do cliente. "Implementado" neste documento significa evidência no código/documentação, não confirmação em produção.

## 1. Fontes e limitações

Fontes principais consultadas:
- `docs/details.md` — inventário amplo do cliente e do servidor, com data interna de geração **2026-05-16**.
- `docs/database/INDEX.md` e arquivos `docs/database/details/TBL_*.md` — catálogo e contagens da exportação de dados.
- `docs/memory/stat-feature-foundation.md` — notas posteriores sobre integração de sistemas de atributos, RPCs, login e pendências.
- `docs/memory/daily-act.md` — contrato e produtores do painel de atividades.
- Código em `internal/application/**`, `internal/presentation/rtmp/handlers/**`, `internal/presentation/rtmp/dispatcher.go` e `internal/application/item/service.go`.

**Limitação importante:** a documentação `docs/details.md` tem data de maio de 2026 e contém listas que entram em conflito com notas de pesquisa mais recentes. Por isso, não deve ser usada isoladamente como estado atual. A matriz abaixo registra as divergências e exige inspeção do registro final do dispatcher e dos testes antes de qualquer correção.

Não foi possível, nesta rodada, comprovar a comparação direta com o MC.LEZI nem consultar o banco de produção. Quantidades do catálogo são contagens da exportação/documentação, não contagens garantidas do banco ativo.

## 2. Visão geral do inventário técnico

| Indicador documentado | Valor | Interpretação |
|---|---:|---|
| RPCs distintos referenciados pelo cliente Flash | ~878 | Superfície outbound estimada no inventário de maio |
| Callbacks inbound | ~250 | Estimativa documental |
| RPCs registrados no servidor | ~525 | Valor do inventário de maio; requer atualização |
| Pacotes de handlers | 33 | Valor do inventário de maio |
| Fallbacks silenciosos | 24 | Valor do inventário de maio; requer nova contagem |
| Tipos de efeito de item em stub | 15 | Lista em `phase4Stubs` documentada |

Esses indicadores não são diretamente comparáveis: um RPC pode ter alias, ser sobrescrito por registro posterior ou ser implementado por um caminho diferente. A regra do dispatcher é **last registration wins**; portanto, a busca por nome precisa verificar a ordem real de registro.

## 3. Matriz por domínio

Legenda:
- **Código presente:** serviço/handler localizado em documentação ou inventário.
- **Parcial:** há operações, mas faltam fluxos, dados ou integração.
- **Stub/ausente:** fallback sem operação efetiva ou RPC não registrado.
- **QA pendente:** precisa ser testado no cliente Flash e em persistência.
- **Não comparado:** ainda não confrontado com MC.LEZI.

| Domínio | Evidência/catalogação | Lacunas e validações prioritárias |
|---|---|---|
| Autenticação e personagens | Login, criação/seleção, troca de linha e senha secundária documentados | Bloqueio por tentativas, nonce/token de sessão, auditoria de falhas; revisar senha secundária padrão sem bloquear contas existentes |
| Mundo, mapas e movimento | 209 mapas documentados; transporte e sincronização de cena descritos | Cruzar portais, destinos, coordenadas, instâncias e requisitos; validar no cliente |
| Combate e recompensas | Motor de combate e tabelas de loot de chefes documentados | Regressão de tickets, moedas, drops, EXP, grupo e encerramento de batalha |
| Personagem e atributos | Refatoração de stats, normalização de pontos e sincronização Final* documentadas | Validar HP/MP/ATK/DEF/velocidade, retroatividade e consistência pós-relogin |
| Itens, inventário e equipamentos | 76 RPCs de item no inventário de maio; bolsas, banco, equipamentos e modificações | 15 tipos de efeito ainda documentados em `phase4Stubs`; confirmar quais permanecem stub no HEAD atual |
| Habilidades e progressão de classe | Skills normais e life skills descritas como implementadas | Validar livros, aprendizagem, rank, atalhos, requisitos e efeitos percentuais |
| Agricultura/fazenda | Fazenda, plantio, vigor, estágios visuais e colheita documentados | Outras profissões (pesca, ervas, culinária, alquimia, armas ocultas, costura) não comprovadas por esta fonte; `newCook`/`newMedicine` listados como ausentes em maio |
| Pets e evolução | Sistema de pets, arena, talentos, pedras, fada e evolução descritos em notas técnicas | Confirmar operações de captura/contrato, evolução, bônus, habilidades, persistência e wire do cliente |
| Enciclopédia de mascotes | `TBL_CREATURE_HANDBOOK`: 92 registros na exportação | Confirmar ativação, contador, bônus e habilidades por coleção; comparar cadeias com cliente e MC.LEZI |
| Medalhas | Serviço e estado de medalhas aparecem nas notas de stat-feature | **Divergência:** `docs/details.md` lista medalhas como não registradas; notas posteriores descrevem serviço/handlers reais e remoção de stub conflitante. Verificar dispatcher final e testes antes de classificar |
| Runas | Notas posteriores descrevem bolsa, chips e operações de encaixe; `exchangeRune` já foi implementado em uma etapa posterior segundo a nota de serviço | **Divergência:** inventário de maio lista todas como não registradas. Verificar HEAD atual, registro efetivo, persistência dos encaixes e conversão |
| Pedras de selo | Notas posteriores descrevem cálculo do bloco de atributos e operações de painel | **Divergência:** inventário de maio lista como não registradas. Verificar handlers, wire, dados de login e QA |
| PRS / almas | Notas posteriores registram coleta, chips, árvore e aparências com implementação progressiva | Atualizar lista de RPCs, validar limites diários, custo, persistência e callbacks |
| Hắc Diệu Thạch | Serviço e quatro RPCs documentados como implementados | Validar pontos gratuitos, pagamento alternativo, reset e atributos no cliente |
| Formação mágica (Pra Buff) | Serviço de oito trilhas, até nível 30, e estado de login documentados | Bônus de combate, limites por renascimento e calibração de custos ainda aparecem como pendências |
| Despertar | Pontos e habilidades de despertar documentados | Validar limites, redução, requisitos, bônus e retroatividade |
| Estrelas / instância zodiacal | Seis RPCs de estrelas e três da instância descritos como implementados | QA do cliente, tentativas diárias, pontuação e recompensas |
| Montarias | Tabelas e código de aparência/equipamento encontrados | **Divergência:** notas de maio dizem não registrado; nota posterior diz roteador ainda adiado e `beginMounting` permanece no handler de pet. Confirmar discriminador pet x montaria e preservar montaria de pet |
| Asas | Catálogo, penas, encaixes, cores e atributos presentes no projeto | Operações de evolução e efeitos de item precisam ser confrontados com o estado atual; não presumir concluído |
| Guarda-roupa e receitas | 93 itens de catálogo de guarda-roupa e operações de dress documentadas; receitas/chips | Validar extração, transformação em lote, fragmentos, anúncios e persistência |
| Mặc Ý Tụ Cẩm | Catálogo de conjuntos e níveis encontrado em investigação anterior | Resposta inicial vazia/fixa documentada; recuperar estado persistente e operações de fabricação/evolução |
| Coração dos Monstros | Quatro tabelas catalogadas na investigação anterior | Operações do cliente e servidor ainda precisam ser cruzadas; não classificar como funcional |
| Medalha de Explorador | 100 níveis e serviço de evolução documentados em nota posterior | Validar pontuação, limites, bônus e recompensas |
| Conquistas e títulos | 604 conquistas, 739 requisitos e 472 títulos na exportação consultada | Recompensas secundárias em texto livre não estruturadas; progresso retroativo e anúncios precisam QA |
| Atividades diárias | 44 registros na exportação; serviço e cinco tiers documentados | Produtor confirmado na nota: login tarefa 29; tarefas 1–28 e 30 ainda precisam ser ligadas às atividades de origem |
| Festivais/eventos | 32 registros de festival e 84 IDs de atividade citados | Validar janela temporal, resgate único, reset, premiação e handlers |
| Minijogos/loterias/tesouro | RPCs de cliente catalogados | Vários grupos listados como não registrados no inventário de maio; confirmar se houve implementação posterior |
| Instâncias/labirintos | 85 mapas classificados como instâncias na exportação consultada | Cruzar os oito labirintos, regras de entrada/saída, tickets, recuperação, primeira conclusão e reset |
| Guildas | Serviços de criação, associação, contribuição e guerra documentados | `getGuildInfo`/`getGuildList` conflitavam com stub em inventário antigo; construções e habilidades de guilda incompletas |
| Casamento/social | Amizade, bloqueio, tutor, irmandade e proposta/aceitação de casamento documentados | Cerimônia, anéis, intimidade e fluxo NPC de tutor incompletos |
| Comércio direto | Sete operações de trade descritas | Testar vinculação, desconexão, cancelamento, atomicidade e duplicação |
| Leilão/correio | Estruturas de tabelas e RPCs de cliente identificadas | Inventário de maio lista operações como stub; prioridade para transação atômica, anexos e idempotência |
| Rankings | Categorias de ranking identificadas | `getRankList` documentado como stub/lista vazia; ranking geral e de guilda precisam implementação/validação |
| Administração/GM | APIs de painel e ações administrativas documentadas | Cobertura de permissões, auditoria antes/depois, tentativas negadas e segregação ADM/GM |
| Segurança e integridade | Comparação em tempo constante e migração de hash documentadas | Rate limit/login lockout, sessão assinada, nonce, trilha de auditoria e idempotência entre subsistemas |
| Correio de suporte/denúncias | RPCs de atendimento identificados | `callGm`/chat GM e anti-addiction aparecem como stub/ausentes no inventário de maio |

## 4. Divergências que precisam ser resolvidas antes de abrir correções

1. **Documento antigo x notas posteriores:** `docs/details.md` é datado de 2026-05-16; `docs/memory/stat-feature-foundation.md` registra mudanças posteriores. Não reutilizar a lista antiga de RPCs ausentes sem conferir o código atual.
2. **Registro final do dispatcher:** como o último registro sobrescreve o anterior, localizar cada RPC em todos os registradores e verificar a ordem de `Register`.
3. **Montarias:** distinguir montaria vestível de montaria de pet; não substituir o handler compartilhado sem discriminação comprovada.
4. **Medalhas/runas/pedras de selo/PRS:** conferir handlers e serviços mais recentes, pois notas posteriores contradizem a tabela de stubs antiga.
5. **Efeitos de itens:** confirmar no `phase4Stubs` atual os 15 tipos antes de implementar. O comportamento seguro atual é não consumir item quando não suportado.
6. **Fazenda x profissões:** agricultura implementada não comprova as sete famílias profissionais.
7. **Conquistas:** painel e resgate de título não comprovam entrega de todas as recompensas secundárias.
8. **Banco ativo e MC.LEZI:** contagens de exportação não comprovam o conteúdo do Supabase atual nem a equivalência com a Lezi.

## 5. Prioridade sugerida para a recuperação

| Ordem | Frente | Critério de saída |
|---:|---|---|
| P0 | Reconciliação do estado real do código | Inventário novo dos handlers, stubs, effect stubs e ordem de registro |
| P0 | Integridade econômica | Testes de atomicidade/idempotência para loja, trade, correio, leilão e recompensas |
| P0 | Segurança de conta e administração | Rate limit, sessão, permissões e auditoria definidos sem quebrar contas existentes |
| P1 | Conteúdo central ausente | Recuperar operações de instâncias, labirintos, profissões e eventos |
| P1 | Sistemas de personagem | Validar atributos, despertar, alma, runas, medalhas, asas e montarias |
| P1 | Sistemas sociais | Guildas, casamento, tutor, leilão, correio e rankings |
| P2 | Conteúdo complementar | Minijogos, loterias, transformações e sistemas sazonais |
| P2 | Comparação MC.LEZI | Comparação de dados e regras com preservação das melhorias Sirius/PT-BR |

## 6. Checklist obrigatório por sistema

- [ ] Referência original identificada no cliente/dados MC.LEZI.
- [ ] Catálogo e IDs conferidos.
- [ ] RPC outbound do cliente identificado.
- [ ] Handler final registrado e não sobrescrito por stub.
- [ ] Serviço de domínio implementado.
- [ ] Persistência e migration verificadas.
- [ ] Custos, moedas, vínculo e limites conferidos.
- [ ] Callbacks e atualização em tempo real conferidos.
- [ ] Testes unitários e integração aprovados.
- [ ] Teste no cliente Flash aprovado.
- [ ] Persistência após relog/reinício validada.
- [ ] Regressão de economia, itens, atributos e missões aprovada.
- [ ] CI aprovada antes do merge.
- [ ] Deploy e smoke test aprovados depois do merge.

## 7. Regra de preservação

A recuperação não deve substituir indiscriminadamente o banco ou os arquivos do Sirius pelos dados da Lezi. Preservar:
- traduções PT-BR;
- correções de economia e vinculação;
- rebalanceamentos aprovados;
- correções de missões e progressão;
- melhorias de inventário, pets, asas e equipamentos;
- sistemas já confirmados no cliente.

Toda divergência deve ser resolvida por comparação por ID, campo, regra e dependência, com decisão explícita de manter, mesclar ou reconstruir.

## 8. Estado desta consolidação

**Concluído:** criação da matriz documental inicial e registro das divergências mais importantes.

**Ainda não concluído:** varredura automatizada atual do HEAD, teste dos handlers no cliente, consulta ao Supabase de produção e comparação direta com MC.LEZI.

**Nenhuma alteração de runtime, migration, Supabase ou Railway foi realizada nesta consolidação.**


## 9. Auditoria de reconciliação do HEAD — primeira passada (2026-12-06)

Esta seção registra inspeção direta de arquivos do branch padrão após a criação da matriz. É evidência mais recente que o relatório `docs/details.md` (2026-05-16), mas ainda não substitui testes end-to-end.

### 9.1 Achados confirmados no código

| Área | Evidência atual | Classificação corrigida |
|---|---|---|
| Montaria vestível | `handlers/mount/dress.go` define `RegisterRiding`; `cmd/gameserver/main.go` chama `mountHandler.RegisterRiding(dispatcher, petHandler.BeginMounting, nil)` depois de registrar os handlers de mount. Há teste `handlers/mount/dress_test.go` para dress próprio e fallback de pet. | Não classificar como ausente. Roteador está ligado; falta QA de aparência ao desmontar, pois `SetDismountAppearance` pode permanecer sem provider e emitir defaults "0". |
| Selo de pedra | `handlers/stoneseal/handler.go` registra get/set/remove/remove-all/swap/bore/succinct; nota de pesquisa descreve serviço, persistência JSONB, custos e testes. | Operações presentes; validar no cliente e verificar atomicidade (nota diz que sequência consume/deduct/save não é transacional). |
| Medalha | `handlers/medal/handler.go` registra getMedalInfo/moveMedal/arrangeMedalBag/upMedal/breakMedal. `handlers/activity/handler.go` registra initEMPanel/levelUpEMedal/levelUpEMedalByGold. | Não classificar todo o sistema como ausente. O push de concessão `updateMedalInBag` continua explicitamente fora de escopo; verificar os demais callbacks e o fluxo de aquisição. |
| Guilda e construções | `handlers/guild/handler.go` registra clickBuild/execBuildFunc/constructBuild/finishCreate/finishUpgrade/resetConstruction/createGuildBuildings, guildLevelUp, developSkill e operações de membro/banco. | Construções e progressão possuem handlers; não são ausência total. Falta validar regra, persistência e execução em jogo. |
| Rune | `handlers/rune/handler.go` registra oito RPCs: getRuneBagData, exchangeRune, runeMove, arrangeRuneBag, runeSet, runeRemove, runeUpLvl, runeResolve. `application/rune/service.go` possui estado persistente de rune/chip bag. | Operações registradas, mas nota técnica afirma que `exchangeRune` é no-op por falta de tabela de conversão. Inspecionar os demais métodos e testar os slots. |
| Ranking | `handlers/ranking/handler.go` registra `rankGet` e `getRankList`; `rank_get.go` valida seis categorias, mas retorna estrutura vazia; `GetRankList` é stub. | Handler existe, dados/consulta real não existem. |
| Guild info/list | `handlers/stub/handler.go` registra getGuildInfo e getGuildList como no-op. `cmd/gameserver/main.go` registra guild handler (linha ~587) e stub handler depois (linha ~849); stub vence por ser último registro. | Sobrescrita confirmada. É uma lacuna real de dispatcher, não ausência de pacote de guilda. Corrigir apenas após teste de registro e implementação de payload compatível. |
| Correio e leilão | `handlers/stub/handler.go` ainda registra addMail/getMail/auctionSearch/closeAuction como no-op. Nenhum handler de correio/leilão foi localizado nesta passada. | Lacuna real de operações centrais; priorizar investigação de protocolo e transações antes de implementar. |
| Efeitos de itens | `application/item/service.go` ainda contém `phase4Stubs` para 15 tipos: 510, 511, 514, 515, 517, 518, 519, 521, 522, 523, 524, 525, 527, 551, 552. | Ausência confirmada no código atual consultado. O stub evita consumir item; manter esse comportamento seguro até implementar cada efeito. |

### 9.2 Falsos positivos corrigidos na matriz

- **Montarias:** relatório antigo dizia RPCs não registrados. O roteador atual está ligado em `main.go` e possui teste unitário. Não reimplementar.
- **Medalhas:** o relatório antigo dizia que todo o sistema não estava registrado. A bolsa e evolução básica têm handlers; o que falta é fluxo de concessão server-side e QA.
- **Selo de pedra:** o relatório antigo dizia não registrado. Há sete RPCs registrados e serviço de persistência.
- **Construções de guilda:** o relatório antigo classificava clickBuild/execBuildFunc como ausentes. Ambos aparecem registrados junto às operações de construção e conclusão.
- **Runas:** o relatório antigo dizia que todas as operações estavam ausentes. Oito RPCs estão registrados; entretanto, exchangeRune permanece documentado como no-op e a implementação dos mutadores exige validação individual.

### 9.3 Sobrescritas e no-op confirmados

1. `getGuildInfo` e `getGuildList`: stub registrado depois do guild handler; resposta final é no-op.
2. `getRankList`: ranking handler registra depois do stub, mas sua própria implementação também retorna nil (no-op).
3. `addMail`, `getMail`, `auctionSearch`, `closeAuction`: permanecem no stub handler.
4. `rankGet`: aceita seis categorias, mas devolve dados vazios por não haver fonte de ranking modelada.
5. `exchangeRune`: RPC registrado, porém a nota de implementação descreve retorno sem conversão até que a tabela de taxas seja modelada.

### 9.4 Próximos alvos de auditoria (não executar correções ainda)

- Comparar todas as chamadas `dispatcher.Register` e calcular o vencedor por nome, incluindo aliases e registradores condicionais.
- Extrair os RPCs do cliente e gerar diff automatizado com o mapa final do dispatcher; classificar cada ausência em: nunca registrado, sobrescrito por stub, handler no-op, handler real.
- Inspecionar individualmente os oito métodos de rune e seus testes.
- Inspecionar os serviços de guilda/construção e as funções SQL chamadas por cada mutação.
- Inspecionar as 15 famílias `phase4Stubs` contra os dados de itens e arquivos ActionScript, sem remover os stubs.
- Reconciliar o estado atual de correio/leilão e ranking com possíveis branches/commits posteriores antes de abrir plano de implementação.

**Resultado desta passada:** foram identificadas lacunas reais e corrigidos falsos positivos relevantes. Nenhum código de runtime, migration, dado do Supabase ou configuração Railway foi alterado.


### 9.5 Segundo cruzamento — revisão de lacunas antigas contra o código atual

O inventário `docs/details.md` mistura snapshots antigos com informações posteriores. As linhas abaixo foram verificadas diretamente nos handlers atuais e na composição de `cmd/gameserver/main.go`; portanto, a classificação antiga deve ser substituída.

| Família citada como ausente em `docs/details.md` | Evidência atual | Classificação de reconciliação |
|---|---|---|
| Pedras de talento pet | `handlers/pettalent/handler.go` registra 9 RPCs: initTalentPanelData, upTalentSlotLv, arrangeTalentBag, resetTalentSlot, breakTalentStone, fillTalentStone, takeOffTalentStone, moveStoneBagToBag, upTalentStone. `main.go` registra o handler. | Implementação e registro presentes; não é lacuna de ausência. Validar operações no cliente. |
| Alma / Soul Gem | `handlers/soul/handler.go` registra openBag, lockSoul, soulLevelUp, putInToExp, transformExp, preySoul, exchangeSoul, putSoulToBag, openPetSoulBag, moveSoul. Serviço documenta persistência de personagem e pet. `main.go` registra o handler. | Implementação e registro presentes; lista antiga de RPCs estava incompleta/desatualizada. Validar callbacks e persistência. |
| PRS / Alma Verdadeira do Pet | `handlers/prs/handler.go` registra 14 operações, incluindo initPRSPanel, addSoulTreeLvl, replace/cancel/activate, move/exchange, coletas e swaps. | Grande parte recuperada e registrada. Não marcar o sistema inteiro como ausente; ainda verificar explicitamente as operações marcadas DEFERRED na documentação de serviço e tabelas de coleta. |
| Despertar | `handlers/awaken/handler.go` registra awakening, ensureBuyAwaken, addAwakenPoint e reduceAwakenPoint. Serviço e handler possuem fluxo de evolução e atualização de atributos. | Implementação presente. Não confundir com lacunas antigas do relatório que listavam apenas parte do fluxo. Exige QA de probabilidades, consumo e bônus. |
| Pedra de talento pet / Pedra pet | `handlers/petstone/handler.go` registra initPetStonePanel, composePetStone, absorbPetStone, resolvePetStone, petStoneSet, removePetStone, getPetStoneByEid, changePetStoneEnergy. | Implementação e registro presentes; não é ausência total. |
| Fadas | `handlers/fairy/handler.go` registra 12 RPCs de painel, crescimento, habilidades, estado e recursos. | Implementação e registro presentes; não é ausência total. |
| Asas | Pesquisa dedicada de 2026-12-02 examinou os fontes Flash e não encontrou handlers Go para addWingFeather/addWingHole/addWingStar/wingJoin/featherUpdate etc.; item type 518 segue em phase4Stubs. | Lacuna confirmada no levantamento especializado; manter pendente. |
| Labirinto e Trials | Buscas por grupos de RPCs não localizaram handlers Go atuais; só referências ao catálogo antigo `docs/details.md`. | Forte indício de ausência, mas requer busca por aliases/nomes alternativos e revisão de eventuais registradores genéricos antes de fechar. |
| World boss e bloody battle | As buscas por RPCs de world boss localizaram apenas comentários de stubs antigos, não handlers ativos. | Forte indício de ausência; conferir aliases, eventos agendados e tabelas antes de encerrar. |
| MCZD / Monster Challenge Zone | Não foram encontrados handlers atuais para startFightMCZD/getMCZDConf/getMCZDData/MCZDAddMoreTime/replayMCZDFight. | Forte indício de ausência; conferir variações de caixa/nomes alternativos e integração de combate. |

### 9.6 Comportamento importante do dispatcher

A implementação atual de `RPCDispatcher.Register` faz atribuição direta `d.handlers[method] = handler`. Portanto, **o último registrador vence silenciosamente**. Não há erro de duplicidade nem alerta. Isso confirma o risco encontrado para `getGuildInfo`/ `getGuildList` e exige que o diff automatizado seja baseado na ordem real de chamadas em `cmd/gameserver/main.go`, não apenas na existência textual de um `Register`.

O dispatcher também aplica rate-limit antes de localizar/executar o handler e registra argumentos completos em métodos não quiet. Isso deve ser incluído na matriz de comportamento e na futura revisão de segurança; não alterar nesta etapa.

### 9.7 Correções de classificação prioritárias desta passada

- Remover da lista de "não registrados" as famílias Pet Talent, Soul Gem, PRS, Awakening, Pet Stone e Fairy, substituindo por status de implementação presente + QA/pendências específicas.
- Manter asas como lacuna confirmada, apoiada por pesquisa dedicada dos fontes Flash e pelo stub do item type 518.
- Não declarar labirinto, Trials, World Boss, Bloody Battle ou MCZD como ausência definitiva até excluir aliases e registradores alternativos.
- Não usar `docs/details.md` como fotografia do HEAD: o arquivo declara geração em 2026-05-16, enquanto existem implementações documentadas e arquivos atuais posteriores.

**Resultado da segunda passada:** seis famílias anteriormente classificadas como ausentes têm handlers atuais; asas permanece uma lacuna comprovada; cinco grandes famílias de conteúdo mundial/competitivo permanecem sob confirmação final. Nenhuma alteração funcional foi feita.


### 9.8 Revisão dos candidatos do levantamento RPC de 2026-11-29

Foram rechecados os três candidatos daquele relatório e dois pontos de controle adicionais:

| Método | Resultado atual comprovado | Classificação |
|---|---|---|
| `cancelPetFollow` | `handlers/pet/handler.go` registra `CancelPetFollow`; implementação em `management.go`. | Falso positivo antigo; handler existe. |
| `createGuildBuildings` | `handlers/guild/handler.go` registra `CreateGuildBuildings`; implementação em `guild/buildings.go`. | Falso positivo antigo; pertence ao handler de guilda, não ao de cena. |
| `getDailyOnlineAct` | Presente na lista ativa de `handlers/stub/handler.go`; a chamada explícita do cliente está em `docs/client/system/Core.as`. | Lacuna real: cliente chama método e servidor responde pelo stub no-op. |
| `checkLimitWingEffect` | `handlers/item/handler.go` registra `CheckLimitWingEffect`; implementação em `item/misc.go`. | Coberto; não confundir com o sistema de evolução de asas, que permanece ausente. |
| `getTodayOnlineTime` | Registrado primeiro em auth com retorno escalar 0; activity registra depois e retorna objeto `{t,f}`, lendo o serviço de atividade diária. | Colisão intencional/efetiva com last-registration-wins; a implementação de activity prevalece. Manter teste para impedir regressão na ordem. |

O relatório `docs/research/2026-11-29_client-server-rpc-compatibility-audit.md` deve ser tratado como linha de base histórica: os candidatos `cancelPetFollow` e `createGuildBuildings` já foram resolvidos no código, enquanto `getDailyOnlineAct` permanece um no-op real.

### 9.9 Escopo e limite de cobertura do cruzamento

A inspeção atual confirmou a regra last-registration-wins e corrigiu candidatos concretos, mas ainda não é um diff matemático integral de todos os ~878 nomes do cliente. A busca de código do GitHub é adequada para localizar referências e handlers, porém não substitui a extração local completa dos arquivos ActionScript nem a enumeração sintática de cada chamada dinâmica. A próxima etapa técnica precisa produzir dois inventários reprodutíveis (cliente e servidor), resolver duplicidades pela ordem de composição de `main.go` e comparar os conjuntos antes de declarar percentuais finais de cobertura.


### 9.10 Lote — inventário dos stubs efetivamente registrados no HEAD

Fonte primária: `internal/presentation/rtmp/handlers/stub/handler.go`. O registrador atual instala 20 nomes por `stubHandler`, que sempre retorna `nil, nil`, sem executar serviço nem enviar callback. A lista é diferente do arquivo legado `stub_handler.txt`, que não deve ser tratado como código ativo. A exceção no mesmo registrador é `inInstanceMap`, que possui implementação real e consulta `GetSceneInstanceID() > 0`.

| RPC ativo em stub | Evidência do cliente / impacto | Situação |
|---|---|---|
| `getDailyOnlineAct` | Chamada explícita em `docs/client/system/Core.as` com Responder `onGetOnlineActive`. | **Falha funcional confirmada:** cliente aguarda resultado, servidor devolve nil sem payload. |
| `auctionSearch` | Chamada explícita com Responder em `AuctionPanel.as`; catálogo `TBL_AUCTION` descreve resultado da busca e índices usados pela UI. | **Falha funcional confirmada:** painel recebe nil em vez da lista/estrutura de busca. |
| `getLimitTimeShop` | Chamada explícita com Responder em `SystemShopPanel.as`. | **Falha funcional confirmada:** aba de loja por tempo limitado não recebe dados. |
| `submitAddict` | Chamada explícita com Responder em `AddictEnterPanel.as`. | **Falha funcional confirmada:** submissão anti-vício não é processada. |
| `closeAuction` | Chamada direta no painel `AuctionPanel.as` e `PMAuctionPanel.as`. | Stub sem ação; fechamento/cancelamento deve ser conciliado com o RPC de cancelamento e o ciclo de leilão. |
| `fixFlyState` | Chamado em `Creature.as` e `StageMain.as` para corrigir estado de voo. | Stub sem ação; risco de estado visual de voo ficar inconsistente. |
| `addMail`, `getMail` | Presentes no registrador ativo; documentação `TBL_MAIL.md` descreve operações de envio e caixa de entrada. | Stub sem ação; verificar se são realmente chamados pelo cliente atual ou caminhos legados, e recuperar o contrato de correio antes de implementar. |
| `getGuildInfo`, `getGuildList` | Handler de guilda registra implementações reais, mas o stub é registrado depois. | **Sobrescrita comprovada:** a ordem em `main.go` faz os stubs vencerem; corrigir a ordem/duplicidade antes de avaliar o serviço como funcional. |
| `getActivityInfo` | O código da arena pet usa nomes próprios `getPetArenaActivityInfo` e `getPetArenaDataActivity`; a pesquisa direcionada não comprovou chamada atual a este nome genérico. | Stub ativo; uso atual ainda não confirmado. |
| `onlineReport` | `Player.as` inicia timer de 10 minutos e invoca método `onlineReport`; a busca por chamada literal não encontrou a linha do dispatch dinâmico. | **Falha funcional provável/forte:** cliente agenda o relatório, servidor responde nil; recuperar argumentos e efeito esperado. |
| `getRepeatSysMsg`, `getHeadline` | Ativos em stub e presentes na lista quiet do dispatcher; a pesquisa textual não confirmou chamada literal (possível dispatch por Proxy). | Stubs confirmados; uso no cliente atual ainda requer rastreamento de chamadas dinâmicas. |
| `callGm` | Ativo em stub; referência antiga documenta fluxo de suporte/GM. | Stub confirmado; validar se painel/atalho continua acessível no SWF atual. |
| `product`, `uc`, `gtg`, `ex`, `gg` | RPCs curtos ativos em stub; `RPCConfig.as` contém limites para alguns nomes, mas não foi fechada a semântica de cada operação nesta passada. | Stubs confirmados; classificar como legado ou fluxo ativo após rastrear call sites e payloads. |

### 9.11 Sobrescritas adicionais identificadas na ordem real de main.go

A inicialização registra guilda antes do stub global; em seguida, no bloco final, `stubHandler.RegisterHandlers(dispatcher)` instala `getGuildInfo` e `getGuildList` sobre as funções da guilda. Como `RPCDispatcher.Register` usa atribuição direta, os métodos reais ficam inacessíveis por esses nomes. Isso é mais grave que um stub isolado: o serviço e os métodos existem, mas a rota efetiva não os alcança.

O ranking é registrado imediatamente depois do stub. Portanto, `getRankList` não está na lista atual de 20 stubs, mas a implementação final em `handlers/ranking/rank_get.go` também declara explicitamente que é um stub e retorna `nil, nil` até existir persistência de ranking. A documentação antiga descreve o estado funcional correto, mas a classificação precisa distinguir stub global de handler nominalmente dedicado.

`getTodayOnlineTime` não é um dos 20 stubs ativos. Auth registra primeiro uma versão escalar que retorna zero; Activity registra depois a versão de contrato `{t, f}` e usa `DailyActService`. A versão de Activity prevalece na ordem atual. Preservar teste de registro para evitar que a versão de auth volte a vencer.

### 9.12 Prioridade de recuperação derivada deste lote

1. Corrigir roteamento de `getGuildInfo` e `getGuildList` para não permitir que o stub posterior substitua o handler de guilda.
2. Recuperar contrato e implementar `auctionSearch` e o ciclo completo de leilão (listagem, lance, lance máximo, cancelamento, recebimento e fechamento) com transações atômicas e validação de propriedade.
3. Recuperar `getLimitTimeShop` a partir do SWF e dos catálogos/rotação originais; não inventar payload ou preços.
4. Recuperar `getDailyOnlineAct` e alinhar seu contrato com o painel diário existente, sem confundir com `getCharDiaryData`, `getDailyActAward` e `getDailyPanelAwardState` já registrados.
5. Implementar `fixFlyState` com base no estado de montaria/voo e callbacks existentes, sem permitir que o cliente defina estado autoritativo.
6. Recuperar `submitAddict` e os RPCs correlatos somente após identificar a política original e as exigências legais aplicáveis.
7. Auditar correio, GM, ranking e relatórios de sessão; identificar chamadas dinâmicas e os payloads reais antes de implementar.

**Resultado deste lote:** 20 nomes registrados como stubs genéricos; 1 exceção real (`inInstanceMap`); 2 rotas de guilda comprovadamente sobrescritas; 1 handler de ranking nominalmente dedicado, mas ainda no-op; e vários métodos com call sites do cliente comprovados. Nenhuma alteração funcional foi realizada.


### 9.13 Lote — contratos de resposta e callbacks Flash ↔ Go

Esta passada confrontou handlers Go e pontos de consumo ActionScript. A presença de `SendCallback` isoladamente não prova compatibilidade: o callback precisa ter nome, quantidade/ordem de argumentos e estrutura de campos compatíveis com o consumidor Flash.

| Fluxo | Contrato/consumidor observado | Estado e lacuna |
|---|---|---|
| Compra de loja / VIP | Go envia `onUPP({currencyKey:newMoney})`, `onAddItem(itemData)` e atualizações por slot `onAddCharactorSlot`; VIP shop documenta o mesmo fluxo. | Padrão de integração documentado. Ainda validar campo a campo no `CallBack.as` e após relog, mas não classificar como ausência de callback. |
| Recompensa de combate | Go percorre itens da recompensa, emite `onAddItem` e `onAddCharactorSlot`; envia atualização de recursos via callbacks dedicados. | Padrão presente; revisar consistência para recompensas múltiplas, pilhas e itens vinculados. |
| Pet: equipamento/habilidade | Go envia `onUpdatePet(petId, slotKey, value)`, `onMinusMoney` e refresh de propriedades. | Atualização em tempo real presente em vários fluxos; auditoria de regressão necessária por operação e slot. |
| Vida profissional | Utilitário Go envia `onUpdateLearnedSkill(skillId)` e `onUpdateLifeDex({prop,value})`. | Callback presente; precisa comparar o nome/argumentos com os listeners Flash e conferir persistência da experiência profissional. |
| Medalha explorador | Serviço e handler têm RPCs de inicialização/evolução; callback exato deve ser validado por contrato antes de marcar como completo. | Não há prova suficiente nesta passada para fechar a compatibilidade de todos os callbacks. |
| Alma / Soul | Implementação presente; documentação específica deve ser usada para contratos de retorno e callbacks. | Evitar inferir compatibilidade só pela existência dos handlers. |

#### Contratos de resposta conhecidos como quebrados

- `getDailyOnlineAct`: cliente em `docs/client/system/Core.as` usa `Responder(onGetOnlineActive)`; o callback recebe um inteiro e trata `-1` como estado especial. O servidor registra o método no stub genérico, que retorna `nil, nil`. Resposta incompatível confirmada.
- `auctionSearch`: `AuctionPanel.as` usa `Responder(onAuctionSearch)` e espera dados para preencher a grade; o servidor registra o método no stub genérico e retorna nil. Resposta incompatível confirmada.
- `getLimitTimeShop`: `SystemShopPanel.as` usa `Responder(onGetLimitTimeShop)`; o método está no stub genérico e retorna nil. Resposta incompatível confirmada.
- `submitAddict`: `AddictEnterPanel.as` usa `Responder(onInputAddict)`; o método está no stub genérico e retorna nil. Resposta incompatível confirmada.
- `getRankList`: handler de ranking dedicado retorna nil; o método não fornece lista útil. Não confundir com `rankGet`, que retorna envelope `{data:{desc,key}, name}`, mas atualmente com entradas vazias.
- `getGuildInfo` e `getGuildList`: handlers reais existem, mas são sobrescritos pelo stub registrado mais tarde; o cliente recebe nil. Falha de roteamento confirmada.

#### Padrões que exigem validação de contrato

- `onAddItem`: o Flash usa chaves curtas (documentadas: `t,i,n,c,q,s,tt`) para banner de ganho; não presumir que um DTO completo de inventário é intercambiável com esse payload resumido. Verificar cada emissor.
- `onUPP`: payload é objeto parcial de propriedades/recursos; conferir nomes exatos de moeda e atributos (não enviar nomes de domínio em lugar dos wire keys esperados pelo Flash).
- `onUpdatePet`: contrato posicional `petId, field, value`; qualquer alteração de tipo (número/string) pode impedir refresh silenciosamente.
- Callbacks de cena, batalha e atividade podem ser pushes sem Responder. Para esses casos, comparar também `CallBack.as` e `CallBackGlobal.as`, não apenas os RPCs com `Responder`.

### 9.14 Matriz de risco por camada

| Camada | Defeito observado | Evidência | Próxima validação |
|---|---|---|---|
| RPC → Responder | Retorno nil em operações que alimentam painéis | `getDailyOnlineAct`, `auctionSearch`, `getLimitTimeShop`, `submitAddict` | Extrair tipo/estrutura esperada no ActionScript e escrever testes de contrato |
| Dispatcher → handler | Stub posterior substitui implementação de guilda | Ordem de registro em `cmd/gameserver/main.go` + atribuição direta em dispatcher | Teste que falha se houver duplicidade de nome ou rota final inesperada |
| Handler → callback | Há fluxos com callbacks parciais e campos curtos | Compra, recompensa, pet e vida profissional | Snapshot tests do payload comparados aos listeners Flash |
| Handler → persistência | Callback pode atualizar a UI sem comprovar commit no banco | Não é inferível só pela emissão de callback | Testes de integração: mutar, consultar novamente, relogar e comparar |
| Push → UI de outros jogadores | Atualização local não garante broadcast para observadores | Alguns handlers usam `ctx.Connection`; outros têm broadcaster/scene manager | Testar emissor, proprietário e observadores em conexões distintas |

### 9.15 Conclusão do lote

Há quatro incompatibilidades de resposta explicitamente comprovadas nos painéis/fluxos consultados (`getDailyOnlineAct`, `auctionSearch`, `getLimitTimeShop`, `submitAddict`), duas rotas de guilda que terminam no stub apesar de handler real, e um ranking geral que ainda retorna nil. Em paralelo, compras, recompensas, pet e vida profissional já possuem mecanismos de callback implementados; devem ser validados por contrato e persistência, não reescritos por presunção.

A cobertura integral de todos os listeners `CallBack.as`/`CallBackGlobal.as` ainda não foi fechada. Este resultado é um lote focado em fluxos com evidência direta, não um percentual global de callbacks. Nenhum código funcional, migration ou ambiente de produção foi alterado.


### 9.16 Lote — conferência direta do Supabase de produção (somente leitura)

Projeto consultado: `ikjqpgejmqljiqmogmhy` (Magic Campus Sirius), status `ACTIVE_HEALTHY`, PostgreSQL 17.12. A lista de migrations aplicadas chega a `20261205105023_special_gift_no_overlap`; portanto, o banco não está parado no snapshot de abril usado por alguns documentos antigos.

#### Persistência: evidência de schema e dados

- A divisão do personagem em tabelas funcionais está aplicada: `characters`, `character_progression`, `character_attributes`, `character_wallet`, `character_resources`, `character_life_skills` e `character_feature_states` existem com colunas e defaults coerentes com a migração de split.
- O schema atual contém `character_items`, `character_pets`, `character_skills`, `character_runes`, `character_mounts`, `character_flyers`, `character_stat_features` e `pet_stat_features`. Logo, a ausência de uma migration nova por sistema não pode ser inferida só pelo nome de feature: vários sistemas reutilizam JSONB feature-state ou tabelas compartilhadas.
- A estimativa do catálogo do Postgres no momento da consulta mostrou registros em personagens, itens, mascotes, habilidades, conquistas, daily act e feature-state. Esses valores são estimativas de catálogo (reltuples), não contagens exatas nem prova de integridade linha-a-linha.
- `character_progression` contém `level/experience/rebirth_*/awaken_*/soul_*/class_rank/quest_n`; `character_attributes` guarda atributos-base e pontos; `character_wallet` guarda moedas principais; `character_resources` guarda vigor/movimento/atividade/slots; `character_life_skills` guarda cinco progressões de profissão. A estrutura está persistida em tabelas dedicadas.
- Despertar tem migration específica `20261130113107_fix_awaken_progression_persistence` e repository chama `player.upsert_character_awaken_progression`; isso confirma a correção estrutural de persistência, mas não substitui teste funcional de gravar → reler → relogar.
- Soul progression usa `player.upsert_character_soul_progression`; feature states usam `player.upsert_character_feature_state` e `player.upsert_pet_feature_state`. Montaria, Soul e outros sistemas declaram explicitamente persistência em `character_feature_states`/tabela de pet. Não duplicar schema sem necessidade.
- A migration `20261205105023_special_gift_no_overlap` está aplicada; `special_gift_campaign` e `special_gift_claim` existem. O estado consultado não prova campanhas ativas: as estimativas de linhas não estavam atualizadas e não foi executada contagem exata nem leitura de dados de campanha.

#### Achado crítico de segurança — corrigindo o alerta genérico do catálogo

A primeira listagem do Supabase emitiu advisory dizendo que 44 tabelas estavam com RLS desativado. A inspeção SQL detalhada refinou esse aviso:

- Há **195 tabelas** nos schemas `player`, `data`, `shop` e `public` consultados; **44 estão com RLS desativado**.
- Destas, somente **4 tabelas** têm grants diretos de tabela a `anon`/ `authenticated`: `public.game_tuning`, `public.gateway_config`, `public.gm_settings` e `public.server_settings`. As quatro permitem SELECT, INSERT, UPDATE e DELETE para `anon`, não têm políticas RLS e estão diretamente expostas pelo schema `public` padrão. Isto é uma vulnerabilidade confirmada de alta gravidade.
- As outras 40 tabelas com RLS desligado não apresentaram grants diretos a anon/authenticated na checagem de privilégios; muitas aparecem apenas com `service_role` ou sem grants. Portanto, **não afirmar que todas as 44 estão publicamente acessíveis**. Ainda assim, manter RLS desligado é risco de defesa em profundidade e exige revisar grants por tabela.
- Foram encontrados privilégios EXECUTE para `anon` em **105 funções** no total: 81 em `player`, 8 em `data`, 13 em `public` e 3 em `shop`. Os schemas `player` e `data` têm USAGE concedido a anon/authenticated; a exposição HTTP/PostgREST desses schemas depende da lista de schemas expostos na configuração do projeto, que não foi possível confirmar via SQL nesta passada. Não assumir que os 81 RPCs de player estejam publicados até conferir a configuração da API.
- No schema `public`, foram confirmadas funções mutáveis com EXECUTE para `anon`: `set_kv_setting`, `delete_kv_setting`, `upsert_gateway_config` e `delete_gateway_config`. A definição de `set_kv_setting` permite alterar `server_settings`, `game_tuning` e `gm_settings`; as funções não verificam `is_admin()`. `is_admin()` é security definer e verifica email fixo `admin@gmail.com`, mas isso não protege as funções mutáveis que não o chamam.
- A migration `20260418185152_restrict_function_execute.sql` declara a intenção de restringir funções customizadas a `service_role`, porém as permissões atuais mostram dezenas de funções posteriores/ausentes da lista de revoke com EXECUTE concedido a PUBLIC (logo anon/authenticated). Isso indica que a política de grants não está sendo aplicada de forma abrangente às funções criadas após aquela migration, ou que funções existentes mantiveram grants default. É necessário gerar reconciliação completa de ACLs por função.
- A consulta de configuração `current_setting('pgrst.db_schemas', true)` retornou NULL; isso não prova quais schemas o Supabase API expõe, pois a configuração pode estar fora do banco/definida no serviço. Confirmar no API Settings antes de classificar os schemas customizados como alcançáveis via REST/RPC.

**Não executar a correção automática de RLS ou REVOKE nesta auditoria.** Habilitar RLS sem políticas pode quebrar o painel e o servidor se houver acesso por API; revogar EXECUTE de funções pode interromper o jogo se algum cliente legítimo as chamar diretamente. Primeiro mapear o uso, definir políticas e grants mínimos, depois preparar migration revisável e plano de rollback.

#### 9.17 Próximos testes de persistência (ainda não executados)

1. Para cada feature-state: gravar por serviço, buscar com repository, reconstruir sessão e confirmar igualdade do estado.
2. Para personagem: atualizar progression/attributes/wallet/resources/life_skills em chamadas independentes; verificar que `CharacterRepository.Update` não sobrescreve tabelas split com valores antigos ou defaults.
3. Para itens e moedas: executar fluxo em transação, confirmar débito/consumo/crédito atômicos, reiniciar/relogar e conferir vínculo, quantidade, slots e moeda.
4. Para mascotes: persistir atributos, experiência, habilidades, vida, equipamento e feature JSON; reler por ID e por dono.
5. Para itens de asa: distinguir `character_flyers` (posse/equipamento de voador) de atributos/penas/slots de asa. A existência de `character_flyers` não prova persistência do sistema de penas/forja de asas.
6. Para sistemas sem linhas (leilão/mails/arena etc.), usar testes isolados e fixtures controladas; não criar dados em produção durante a auditoria.
7. Para segurança: listar schemas expostos no Supabase API Settings; comparar ACL de todas as funções com a migration de revoke; revogar anon/auth de funções mutáveis e tabelas sensíveis somente após validar consumidores e desenhar policies.

**Resultado deste lote:** confirmação direta de migrations aplicadas e tabelas persistentes centrais; correção de um falso positivo do advisory (44 RLS-off, mas só 4 com grants diretos anon/auth); e vulnerabilidade crítica confirmada nas quatro tabelas de configuração pública e em funções mutáveis de configuração executáveis por anon. Nenhum dado, ACL, policy, migration, código ou configuração de produção foi alterado.


### 9.18 Lote — integridade transacional dos fluxos de consumo e recompensa (auditoria de código)

Escopo: leitura do código no branch padrão + consulta somente leitura das constraints/indexes atuais do Supabase. Nenhum fluxo foi executado com personagens reais e nenhuma alteração funcional foi feita.

#### Achados confirmados no código

**A. Compra de loja comum e loja de sistema — não atômica**

Em `internal/application/shop/service.go`, `BuyItem` e `BuySystemItem` carregam o personagem, calculam e descontam a moeda apenas no objeto Go, criam/empilham os itens via `itemService.AddItemWithBindAndColor`, e só depois chamam `charRepo.Update`. As gravações de inventário e carteira são operações separadas, sem uma transação compartilhada visível nesse fluxo. Se a criação do item falhar, a carteira ainda não foi persistida; se `charRepo.Update` falhar depois do item criado, o item pode permanecer sem o débito correspondente. Além disso, a leitura do saldo não está protegida por lock/controle de versão nessa operação, então duas compras concorrentes podem carregar o mesmo saldo antes de persistir.

**B. Compra múltipla da loja de sistema — mesmo risco, com vários itens**

`BuySystemItemMulti` calcula os totais, altera o saldo em memória, adiciona itens em loop e salva o personagem somente no final. Uma falha em item intermediário pode deixar parte dos itens já criados sem que a carteira tenha sido debitada. Uma falha no update final também pode deixar o conjunto de itens creditado sem cobrança. Não foi provado que isso já ocorreu; é uma vulnerabilidade de consistência no desenho atual.

**C. Loja VIP — registro de compra antes da entrega**

Em `internal/application/shop/vip.go`, `BuyVIPShopItem` grava `RecordPurchase` (marca o slot como comprado) antes de chamar `buyVIPSlotItem`. Se a cobrança ou entrega do item falhar, o registro pode ficar marcado e bloquear nova tentativa, embora o jogador não tenha recebido o produto. Precisa tornar reserva/compra/entrega atômicas ou usar estado pending + compensação/idempotência.

**D. Soul Train — duas gravações sequenciais**

Em `internal/application/soultrain/service.go`, `Train` deduz cristal e salva o personagem primeiro; depois salva `soul_level/soul_exp` por `SaveSoulProgression`. Se a segunda gravação falhar, o cristal pode ser consumido sem conceder EXP/progresso. Também não há lock transacional envolvendo a leitura do saldo, o cálculo e as duas gravações.

**E. Stone Seal — consumo de pedra separado do estado**

Em `internal/application/stoneseal/service.go`, `SetStone` consome o item do inventário e depois salva o estado da pedra no feature-state. Se o salvamento do estado falhar, o item pode desaparecer sem ocupar o slot. `RemoveStone` e `RemoveAllStone` salvam o estado removendo as pedras e tentam devolver itens em chamadas posteriores; a devolução é best-effort e erros são apenas registrados em log, então pode haver perda de pedra ao remover. Esses caminhos pedem transação única ou outbox/compensação confiável.

**F. Magic Crystal — gravação em ordem inversa ao padrão de cobrança**

Em `internal/application/magiccrystal/service.go`, `persist` salva primeiro o feature-state dos cristais e depois salva a carteira/personagem. Se a gravação da carteira falhar, o cristal pode avançar sem o débito de recursos correspondente. No caminho Recover, o serviço debita um tipo de moeda, devolve duas outras e atualiza o estado em seguida; todas as alterações devem compartilhar a mesma transação.

**G. Pontos positivos: operações atômicas já implementadas**

- `ItemRepository.MoveItems` faz BEGIN/COMMIT, bloqueia itens com `FOR UPDATE`, bloqueia slots destino com advisory xact locks e atualiza movimentos dentro da mesma transação.
- `MovePetEquipment` passa um contexto com a transação para `PetRepository.Save`. O helper `queryRow` reconhece o tx no contexto e usa a mesma transação, permitindo mover itens e salvar o pet atomicamente.
- `UpgradeWingStarAtomic` bloqueia equipamento e material com `FOR UPDATE`, valida dono/template/quantidade e persiste nível de estrela + consumo do material antes de COMMIT.

#### Constraints verificadas diretamente no Supabase

- `player.character_items` tem UNIQUE `(character_id, slot_type, slot_index)`: impede dois itens no mesmo slot, como última barreira contra colisões.
- `player.character_currencies` tem UNIQUE `(character_id, currency_type, season)`.
- `player.character_skills` tem UNIQUE `(character_id, skill_id)`.
- `player.character_stat_features` tem PK composta `(character_id, feature_key)`.
- `player.character_progression`, `character_wallet` e `character_feature_states` têm PK por `character_id` (uma linha por personagem nessas tabelas).
- A tabela `character_feature_states` consultada tem PK apenas em `character_id`; portanto ela representa um documento agregado por personagem. Os novos estados por feature em `character_stat_features` usam chave composta. Não confundir as duas estruturas ao projetar migração ou upsert.
- `character_pets` tem PK em `id`, sem constraint UNIQUE visível para impedir mais de um pet marcado como following. Verificar a função de update/clear e concorrência antes de considerar esse estado protegido por constraint.

#### Matriz de risco e prioridade

| Fluxo | Risco técnico observado | Prioridade sugerida |
|---|---|---|
| Loja comum / sistema / multi | Itens e saldo gravados em operações separadas | P0 — economia/duplicação |
| Loja VIP | Registro de compra pode preceder falha na entrega | P0 — compra bloqueada sem recompensa |
| Soul Train | Moeda salva antes do progresso | P1 — perda de recurso/progresso |
| Stone Seal | Consumo e estado separados; devolução best-effort | P1 — perda de item |
| Magic Crystal | Estado salvo antes da carteira | P1 — progresso sem débito |
| Equipamento de mascote | Transação compartilhada já existe no adapter PostgreSQL | Proteção existente; validar caminho de cache |
| Movimento de item | Transação + locks + UNIQUE de slot | Proteção existente |
| Aprimoramento de estrelas de asa | Consumo e atualização de estrela atômicos no adapter | Proteção existente; validar integração e cache |

#### Plano técnico recomendado (ainda não aplicado)

1. Introduzir uma Unit of Work transacional explícita compartilhada por CharacterRepository, ItemRepository e FeatureRepository; propagar tx via contexto como já feito em MovePetEquipment, mas sem depender de adapters que silenciosamente ignoram o tx.
2. Fazer compras de loja calcular preço e validar estoque/saldo dentro da transação; bloquear linha(s) de carteira com `SELECT ... FOR UPDATE` ou usar UPDATE condicional `balance >= cost` retornando saldo; inserir/empilhar todos os itens e atualizar carteira no mesmo COMMIT.
3. Loja VIP: inserir registro de compra e entregar item/cobrar saldo na mesma transação; adicionar idempotency key/unique constraint que permita retry seguro sem duplicar item.
4. Soul Train: bloquear personagem/progressão, deduzir moeda e salvar Soul progression na mesma transação; evitar dois treinos concorrentes calcularem o mesmo estado inicial.
5. Stone Seal: consumir/devolver item e atualizar JSON/state dentro de uma única transação. Não engolir erro de devolução; falha deve cancelar a operação inteira.
6. Magic Crystal: atualizar carteira e feature-state na mesma transação e serializar mutações concorrentes do mesmo personagem.
7. Criar testes de falha injetada após cada etapa (consumo, grant, carteira, feature-state, commit), verificando rollback completo; incluir concorrência dupla no mesmo saldo/item/slot.
8. Verificar adapters cacheados: mutações transacionais devem atualizar ou invalidar Redis somente depois do commit; em rollback, nenhum cache pode reter estado não confirmado.

**Critério de aceite:** cada operação econômica termina com exatamente um resultado possível: (a) débito + consumo + recompensa + estado persistidos juntos; ou (b) rollback completo, sem alteração em nenhum deles. Repetição da mesma requisição não pode duplicar itens nem cobrar duas vezes.

**Situação:** auditoria estática concluída; não foram feitas correções de código, migrations, alterações no banco ou deploy. Próxima etapa de implementação deve começar por loja comum/sistema/multi e VIP, por afetarem diretamente a economia e o risco de duplicação de itens.


### 9.19 Continuação — viabilidade de transação compartilhada e bloqueios para correção segura

Foi feita uma segunda leitura dos adapters para determinar se basta envolver os métodos atuais em `BEGIN/COMMIT`. **Não basta:** há métodos que ignoram o contexto transacional e usam diretamente `r.db.pool`.

#### Bloqueio técnico confirmado

- `internal/infrastructure/persistence/postgres/transaction_context.go` oferece somente `queryRow(ctx, fallback, ...)`, que reconhece `pgx.Tx` no contexto.
- `PetRepository.Save` usa `queryRow`, por isso participa da transação compartilhada usada por `MovePetEquipment`.
- `ItemRepository.Create`, `Update`, `Delete` e outros métodos ainda chamam diretamente `r.db.pool.QueryRow/Exec`; portanto, passar um contexto com tx não os torna transacionais automaticamente.
- `CharacterRepository.Update` também usa diretamente `r.db.pool.QueryRow` para `update_character_full`, e as rotinas de moedas/progressão precisam ser auditadas e adaptadas ao mesmo executor.
- `item.Service.AddItemWithBindAndColor` faz leitura de pilhas, atualizações de stack e criação de itens por várias chamadas ao repositório. Uma transação externa só será real quando **todas** essas chamadas usarem o mesmo executor/tx.

Assim, não se deve adicionar apenas `Begin/Commit` em `ShopService` e declarar a compra atômica: no estado atual, parte das gravações escaparia da transação.

#### Próximo incremento de implementação (sem deploy)

1. Generalizar o contexto de transação no pacote PostgreSQL com interfaces mínimas para `QueryRow`, `Exec` e `Query`, preservando fallback para pool quando não houver tx.
2. Adaptar primeiro os métodos de inventário usados por `AddItemWithBindAndColor`: consulta de pilhas, `UpdateStack`, busca de slot livre e `Create`. Garantir que o caminho de leitura também veja as alterações não confirmadas da própria transação.
3. Adaptar `CharacterRepository.Update` e todas as rotinas auxiliares que atualizam moedas/class progress para usarem o mesmo executor transacional.
4. Expor uma Unit of Work PostgreSQL com callback que injeta o contexto transacional, e injetá-la em `ShopService` sem acoplar a camada application a pgx.
5. Criar testes de integração com rollback forçado após: (a) atualização de pilha, (b) criação de novo slot, (c) débito de moeda. O resultado esperado em todos os casos é saldo e inventário idênticos ao snapshot anterior.
6. Só então envolver `BuyItem`, `BuySystemItem` e `BuySystemItemMulti` na Unit of Work. Manter o contrato Flash e a política de desconto/vinculação sem mudanças.

#### Salvaguardas para o primeiro PR

- Não modificar funções SQL públicas nem schemas nessa etapa, a menos que os testes provem necessidade.
- Não alterar preços, descontos globais, tipos de moeda, vínculo por moeda, limite de slots, quantidade ou payloads Flash.
- Não fazer backfill nem tocar em personagens existentes.
- Não executar compras reais, grants ou operações em personagens de teste.
- Sem merge e sem deploy até CI + revisão do diff + testes de integração.

**Status atualizado:** desenho transacional detalhado; implementação ainda não iniciada. A primeira alteração de código deve ser a camada de executor transacional compartilhado e seus testes, não uma mudança pontual em apenas um método de compra.


### 9.20 Continuação — bloqueio de cache e status da validação inicial (2026-12-06)

#### Novo bloqueio confirmado no caminho do inventário

A leitura de `internal/infrastructure/cache/cached_item_repo.go` revelou que a camada de cache altera o estado em memória e retorna sucesso sem delegar ao PostgreSQL em vários métodos:

- `Update`: se o personagem está no cache, chama `data.SetItem(it)` e retorna nil; não executa `delegate.Update`.
- `Delete`: remove do cache e retorna nil quando encontra o item, sem delegar ao banco.
- `UpdateStack`: altera a pilha no objeto cacheado e retorna nil, sem gravar no banco naquele momento.
- `Create`: grava primeiro no delegate e só depois atualiza o cache; em conflito, pode executar `SavePlayer` e tentativas de recuperação.

Portanto, mesmo que o adapter PostgreSQL passe a usar o tx do contexto, as operações Update/Delete/UpdateStack que passam pelo `CachedItemRepository` não participam necessariamente da transação: o adapter pode nem ser chamado. Além disso, mutar o cache antes do COMMIT cria risco de estado fantasma se a transação falhar. **A integração de loja deve ser bloqueada até definir um caminho de mutação transacional que só atualize/invalide cache após commit e mantenha rollback coerente.**

Outros métodos do adapter PostgreSQL ainda usam pool diretamente (por exemplo DeleteByCharacterID, CountBySlotType e operações que abrem transação própria). A refatoração inicial não torna automaticamente todo o repositório transacional. Cada método usado no caminho de compra precisa ser classificado e adaptado.

#### Status de CI para o commit de base da camada transacional

Commit verificado: `16ac18d16f275a8d40152019a6b218e0ab16a951`.

- Workflow CI #47616974807: **success**.
- Job Go tests and vet: **success**.
- Job Dashboard typecheck and build: **success**.
- Workflow Export compiled Awakening language source #47616974817: continuava **in_progress** na última consulta.
- Workflow independente build-ptbr-flash-language #47616973676: **failure**. É uma execução separada, não falha do workflow CI principal.

A aprovação da CI principal valida os jobs executados, mas não prova rollback de compras nem correção do caminho cacheado. Ainda não há teste de integração que injete falha após cada gravação e confira rollback total.

#### Decisão de segurança

Não prosseguir para BuyItem/BuySystemItem até:
1. Adicionar detecção explícita de transação ao contexto PostgreSQL (API exportada e testada), sem depender de acesso a chave privada entre pacotes.
2. Definir comportamento de `CachedItemRepository` durante transação: mutações devem ir ao delegate com tx e cache só ser atualizado/inválidado após commit; em rollback, cache permanece igual ao estado anterior.
3. Adaptar todos os métodos do adapter envolvidos na compra para usar o executor do contexto, evitando Begin aninhado que não compartilhe a transação externa.
4. Adaptar CharacterRepository e repositórios de carteira/feature-state usados no mesmo fluxo.
5. Criar testes com Postgres real ou testcontainer para commit/rollback, cache quente/frio e concorrência.

**Resultado:** a CI principal da base está aprovada, mas foi identificado um bloqueio arquitetural adicional no cache. Nenhuma nova alteração funcional foi realizada nesta continuação; sem merge/deploy e sem operações em personagens reais.


### 9.21 Continuação — sincronização limpa do cache após commit e testes unitários

Foram corrigidos dois efeitos colaterais que a primeira versão dos callbacks pós-commit ainda poderia introduzir:

1. Os callbacks usavam `SetItem` e `DeleteItem`, métodos que marcam os itens como dirty/deleted para persistência posterior. Como a operação já foi confirmada no PostgreSQL, isso poderia agendar uma segunda gravação/exclusão no próximo flush. Foram criados `SetItemWithoutDirty` e `DeleteItemWithoutDirty`, usados somente após commit.
2. Uma sincronização confirmada pode encontrar um ID ainda presente em `deletedItems` por uma mutação anterior. Os métodos limpos agora removem também esse marcador pendente, evitando que o flush futuro tente excluir um item já reintroduzido/atualizado.

Também foi corrigida a consulta `CountBySlotType` do adapter PostgreSQL para usar `queryRow` e respeitar o executor transacional, em vez de acessar diretamente o pool.

#### Testes adicionados

Em `internal/infrastructure/cache/player_data_test.go`:
- `TestPlayerData_SetItemWithoutDirty`: atualização confirmada não cria dirty write.
- `TestPlayerData_DeleteItemWithoutDirty`: exclusão confirmada não cria nova exclusão pendente.
- `TestPlayerData_CommittedInventorySyncClearsPendingDelete`: sincronização limpa remove marcador de exclusão obsoleto.

Esses são testes unitários de dirty tracking; ainda não substituem testes de integração PostgreSQL/Redis com rollback real e cache quente/frio.

#### CI observada

- CI #47618446408 (commit anterior): estava em execução com Go tests/vet e dashboard typecheck/build; foi cancelada quando commits seguintes chegaram e dispararam novas execuções.
- CI #47618499406 (commit `08897a7b1f14332cc0035b71554ca1959a76c20f`): pendente na última consulta.
- Export Awakening #47618492715: em execução na última consulta.
- Build Flash PT-BR independente #47618498423: falhou novamente; precisa de investigação separada e não é o job Go/dashboard da CI principal.

**Estado:** sincronização pós-commit e dirty tracking reforçados; validação unitária via CI ainda pendente; testes de integração e transações reais ainda não executados. Não houve merge, deploy, alteração de schema ou operação em personagens reais.
