# Transação PostgreSQL compartilhada para equipamentos de mascotes

## Objetivo

Eliminar a janela de inconsistência entre a movimentação dos itens e a gravação do estado do mascote.

## Implementação

- O repositório PostgreSQL de itens oferece `MovePetEquipment`.
- O método abre uma transação e aplica as movimentações dos itens usando a mesma validação de slots e os mesmos advisory locks.
- O callback de persistência do mascote recebe um contexto que carrega a transação PostgreSQL ativa.
- `PetRepository.Save` usa essa transação para as operações de criação/atualização quando o contexto vem do coordenador.
- O commit só ocorre depois que as movimentações e o salvamento do mascote terminam com sucesso.
- Qualquer erro provoca rollback de ambos os lados.
- Os serviços de equipar e desequipar mascotes usam essa unidade de trabalho quando disponível; adaptadores alternativos preservam compatibilidade com o caminho compensatório.

## Teste de integração

O PostgreSQL descartável valida:
1. Uma atualização do item seguida de falha no callback do mascote reverte ambas as alterações.
2. Uma atualização do item e do registro do mascote bem-sucedida confirma ambas juntas.

O callback do teste usa o contexto transacional recebido para provar que não abre uma segunda conexão.

## Limites

O teste de integração usa uma tabela mínima de estado de mascote para validar a unidade de trabalho. O repositório real participa pela mesma função de contexto transacional; não são executadas migrações nem alterado o banco de produção.

## Segurança

Sem Supabase/Railway, sem dados reais, sem migrações de produção e sem deploy automático.
