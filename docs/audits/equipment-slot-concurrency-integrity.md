# Integridade concorrente dos slots de itens

## Problema

A substituição atômica evita gravação parcial, mas duas transações simultâneas ainda poderiam tentar ocupar o mesmo destino. A função `player.move_character_item` atualiza um item pelo ID e não verifica, por si só, se outro item já ocupa o slot.

## Proteção adicionada no repositório PostgreSQL

- `MoveItem` passa a usar o mesmo caminho transacional de `MoveItems`.
- Cada operação bloqueia as linhas dos itens que serão movidos.
- Todos os itens de um lote precisam pertencer ao mesmo personagem.
- Destinos repetidos no mesmo lote são rejeitados.
- Locks consultivos transacionais por personagem/tipo/índice de destino são adquiridos em ordem estável.
- Após obter os locks, o repositório verifica se cada destino está vazio ou se o ocupante também faz parte do mesmo lote e será movido.
- Um destino ocupado por item externo ao lote retorna `ErrCannotEquip`.
- O lote só é confirmado após todas as verificações e atualizações.

## Cobertura de integração PostgreSQL

O CI usa PostgreSQL descartável e verifica:
1. rollback de lote parcial quando um ID não existe;
2. commit de um lote válido de substituição;
3. rejeição de destino ocupado por item que não participa do lote;
4. duas chamadas concorrentes para o mesmo slot livre: exatamente uma pode vencer;
5. contagem final de ocupantes igual a um.

## Limites

A proteção é aplicada ao caminho de persistência do repositório. Chamadas SQL diretas que contornem o repositório não são cobertas por locks consultivos da aplicação; uma constraint de banco exigiria validar e migrar o schema completo existente, por isso não é introduzida sem auditoria dos dados e dos índices atuais.

## Segurança

Os testes usam schema temporário em PostgreSQL descartável no GitHub Actions. Não conectam ao Supabase/Railway e não modificam dados reais ou configurações de produção.
