# Ciclo de vida dos equipamentos: equipar, substituir, retirar e reconectar

## Escopo

Esta etapa adiciona um teste de aplicação usando o repositório em memória já utilizado pela suíte de itens. O teste verifica as transições e o payload de aparência reconstruído por um serviço novo a partir do estado persistido pelo repositório de teste.

## Cenário coberto

1. Um item antigo ocupa o slot de personagem correspondente à posição 3.
2. Um novo item do mesmo template/posição é equipado no slot zero-based 2.
3. O item anterior é movido para o primeiro espaço livre da bolsa, sem perder o ID.
4. O novo item mantém o SID 3.
5. Um serviço recém-criado reconstrói `equiptList` a partir do mesmo repositório e encontra o item 100 no slot 3.
6. O item é desequipado para a bolsa.
7. Uma nova reconstrução da aparência confirma que o slot 3 não aparece mais.

## O que isso valida

- A transição de substituição não troca a identidade dos itens.
- O item deslocado e o item equipado terminam em posições coerentes.
- A reconstrução de `equiptList` usa o estado consultado pelo serviço, não um cache do serviço anterior.
- A retirada remove o item da lista de equipamentos.

## Limite explícito

O teste usa `itemServiceTestRepo` em memória. Ele não é um teste de integração com PostgreSQL nem comprova sozinho que o Railway/Supabase persistiu dados reais. A camada PostgreSQL chama `player.move_character_item`; validar essa função contra banco de teste exige uma instância de integração configurada no CI. Nenhuma credencial ou banco de produção é usado por este teste.

## Próximo passo

Criar/ativar teste de integração PostgreSQL para `MoveItem`, restrições de unicidade de slot e leitura por `FindBySlot` / `FindEquipped`, seguido por teste de handler para os callbacks Flash `onMoveItem` e aparência.
