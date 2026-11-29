# Recuperação após falha ao salvar equipamentos de mascotes

## Objetivo

Verificar o comportamento de compensação implementado no serviço de mascotes quando a movimentação dos itens é concluída, mas `petRepo.Save` falha em seguida.

## Cenário coberto

1. Um mascote tem o item 9000 equipado.
2. O item 9001 está na bolsa e será equipado no lugar do item 9000.
3. O repositório de itens aceita o lote de substituição.
4. O repositório do mascote simula uma falha ao salvar o novo estado.
5. O serviço envia um segundo lote reverso.
6. O teste confirma que o item 9000 voltou ao slot de mascote, o item 9001 voltou ao slot original da bolsa e o estado salvo do mascote continua apontando para o item 9000.

## O que o teste comprova

A compensação do serviço restaura o estado anterior quando a gravação do mascote falha e a operação de reversão também é aceita.

## Limite explícito

Este é um teste de aplicação com repositórios em memória. Ele não transforma as duas gravações em uma transação PostgreSQL única. Se o processo for encerrado entre o commit da movimentação dos itens e a compensação, ainda pode haver divergência. Uma transação cross-repository exige uma unidade de trabalho compartilhada entre os repositórios e será uma etapa separada.

## Segurança

Nenhum banco real, segredo, migração ou deploy é utilizado.
