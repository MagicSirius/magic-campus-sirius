# Movimentações atômicas de equipamentos de mascotes

## Escopo

O fluxo de mascotes usa `SlotTypePetEquipped` e SIDs próprios (1001..1200), independentes dos 22 slots de equipamento do personagem.

Antes desta alteração, a substituição de equipamento de mascote podia executar até três atualizações de item separadas, usando temporariamente `SlotTypeTempBag`. Uma falha intermediária exigia compensações com novas chamadas independentes.

## Alteração

- O serviço de mascotes usa a capacidade opcional `MoveItems` quando fornecida pelo repositório PostgreSQL.
- Ao substituir, o item antigo vai diretamente para o slot de bolsa liberado pelo item novo, enquanto o item novo vai para o slot de mascote, em um único lote transacional.
- A retirada de equipamento usa um lote de uma movimentação.
- Se a gravação do estado do mascote falhar depois da movimentação dos itens, o serviço tenta restaurar todos os itens em um único lote reverso.
- Adaptadores de teste/alternativos sem a capacidade em lote mantêm compatibilidade pelo caminho legado.

## Testes

- Equipar mascote preserva SID 1001 e aplica bônus.
- Substituição verifica que as duas movimentações são enviadas em uma única chamada em lote.
- Item antigo retorna ao slot de bolsa anteriormente ocupado pelo item novo.
- Desequipamento verifica que uma única movimentação em lote é usada e os bônus são recalculados.

## Limite transacional

A transação cobre as linhas de itens. A persistência do registro do mascote (`petRepo.Save`) continua em uma operação separada; em caso de falha, o serviço tenta compensar com um lote reverso. Não se afirma atomicidade entre as tabelas de itens e mascotes nesta etapa. Uma transação cross-repository exigiria uma unidade de trabalho compartilhada entre os dois repositórios.

## Segurança

Sem migrações, sem alterações nos dados de produção, sem acesso ao Supabase/Railway e sem deploy.
