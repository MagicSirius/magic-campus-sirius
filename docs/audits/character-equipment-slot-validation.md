# Validação dos slots de equipamento do personagem

## Contrato do cliente Flash

O cliente declara 22 SIDs de equipamento de personagem, de 1 a 22 (`GamePredef.SLOT_SID_EQUIP = [1, 22]`). A posição 15 e as posições 16..20 são renderizadas pelo fluxo separado de `updateGodEquipt()`; dress e wing usam 21 e 22.

O servidor persiste o slot como índice zero-based: `template.Position - 1`. Portanto, o handler `equipOn` passa o slot informado pelo cliente para `EquipItem` e o serviço deve validar essa posição antes de mover qualquer item.

## Regra implementada

- Aceitar templates de equipamento de personagem com posição inteira entre 1 e 22.
- Exigir que o slot solicitado seja `Position - 1`.
- Manter a exceção do anel de posição 8, que pode ocupar os índices 7 ou 8.
- Recusar posições inválidas, fracionárias, fora da faixa e equipamentos de mascote (`Kind=9`, posições 50..57), que pertencem ao serviço de mascotes.
- Validar antes de deslocar o item atualmente equipado ou mover o novo item.

## Cobertura de testes

- Slots comuns e especiais: arma, flyer, posição 15, dress e wing.
- Os dois slots possíveis para anéis.
- Rejeição de slot explícito incompatível sem mover nenhum item.
- Rejeição de equipamentos de mascote e posições inválidas.
- Seleção automática de posição especial e segundo slot de anel quando o primeiro está ocupado.

## Limites desta alteração

Não altera a estrutura do banco, dados existentes, templates, callbacks, cliente Flash, Redis, Supabase, Railway ou deploy. A validação é feita no serviço de aplicação para não depender da confiança no argumento recebido do cliente.
