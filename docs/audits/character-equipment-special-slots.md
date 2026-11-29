# Auditoria dos slots especiais de equipamentos de personagens

## Escopo

Complementa a cobertura do ciclo de equipamentos do personagem, separado dos slots exclusivos de mascotes.

## Verificações

- Cobre explicitamente as posições visuais especiais 14 a 22 do cliente Flash, incluindo posições 16 a 20.
- Preserva o mapeamento entre posição de template (base 1) e índice interno de slot (base 0).
- Mantém as regras especiais dos anéis e a rejeição de equipamentos de mascote.
- Simula falha da operação atômica ao desequipar e confirma que o item permanece no slot equipado original.

## Limite

Os testes de aplicação usam repositório em memória para simular falhas e validar o contrato do serviço. A transação PostgreSQL real de movimentação continua coberta pelos testes de integração próprios do repositório, que dependem de um PostgreSQL descartável.

## Segurança

Sem migrações, sem alteração de dados reais, sem acesso ao Supabase/Railway e sem deploy.
