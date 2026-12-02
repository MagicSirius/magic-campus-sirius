# Auditoria técnica das animações — 24 modelos de classe

## Resultado

Foram examinados os scripts ActionScript exportados dos 24 SWFs. O código-base `AbstractGameRes.as` declara oito direções e comportamentos de 0 a 7. `GameRes.as` monta o rótulo de timeline no formato `direção-comportamento` e reproduz essa sequência.

## Direções

| Código | Direção |
|---:|---|
| 0 | Baixo |
| 1 | Esquerda |
| 2 | Esquerda-baixo |
| 3 | Esquerda-cima |
| 4 | Cima |
| 5 | Direita-cima |
| 6 | Direita |
| 7 | Direita-baixo |

## Comportamentos documentados no código

| Código | Constante |
|---:|---|
| 0 | BH_BREATH_SLOW / BH_BREATH_FAST |
| 1 | BH_RUN_FAST |
| 2 | BH_RUN_NORMAL |
| 3 | BH_ATTACK |
| 4 | BH_SIT / BH_DEAD (valor compartilhado) |
| 5 | BH_HURT |
| 6 | BH_DEFENCE |
| 7 | BH_MAGIC |

## Descobertas

- Cada um dos 12 modelos principais (6 classes × masculino/feminino) apresenta 25 rótulos de timeline.
- Cada um dos 12 modelos alternativos apresenta 49 rótulos.
- As variantes alternativas incluem comportamentos 8, 9 e 10, que não possuem constantes explicativas nos scripts-base extraídos. Seus nomes funcionais permanecem pendentes de inspeção visual do timeline.
- Foram encontrados callbacks de parada que chamam `stopAndCall()`; a integração deve preservar o encerramento e o callback.
- O código compartilha o valor 4 entre `BH_SIT` e `BH_DEAD`; não é possível distinguir essas ações somente pelo enum.
- Os SWFs originais não foram modificados e nenhum deploy foi realizado.

## Próxima etapa

Renderizar sequências nomeadas diretamente dos timelines com FFDec, começando por repouso, corrida, ataque, dano, defesa e magia; depois investigar os comportamentos 8, 9 e 10 das variantes alternativas. A associação visual deve ser validada antes de qualquer reutilização no cliente.
