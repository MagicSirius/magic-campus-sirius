# Substituição atômica de equipamentos

## Problema corrigido

Antes desta alteração, `EquipItem` substituía um item por duas chamadas independentes a `MoveItem`: primeiro deslocava o equipamento antigo para a bolsa e depois movia o novo para o slot. Se a segunda chamada falhasse, a primeira já poderia estar persistida.

## Solução

- O domínio define `SlotMove` como uma transição de slot.
- O contrato de repositório inclui `MoveItems`.
- A implementação PostgreSQL executa o lote dentro de uma única transação.
- Se algum ID não existir ou uma instrução falhar, a transação é revertida.
- `EquipItem` envia o deslocamento do item antigo e a entrada do novo item no mesmo lote.
- `UnequipItem` também usa a operação em lote, mantendo uma única estratégia de persistência.

## Testes

- Teste de aplicação simula falha na transação e confirma que os dois itens permanecem nos slots originais.
- Teste de integração PostgreSQL usa um serviço descartável do GitHub Actions.
- O teste de integração força uma movimentação parcial seguida de ID inexistente e confirma rollback da primeira alteração.
- Um lote válido confirma que as duas alterações são gravadas juntas.

## Segurança e escopo

O teste usa banco temporário isolado, schema mínimo criado e removido durante a execução. Não usa Supabase, Railway, dados reais, migrações de produção ou credenciais. Não há deploy automático nesta alteração.
