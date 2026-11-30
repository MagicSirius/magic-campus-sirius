# Labirinto das Chamas do Abismo — auditoria de origem

Fontes cruzadas: dados originais do schema `data` do Sirius (tabelas `data_tbl_quest`, `data_tbl_quest_pre`, `data_tbl_quest_require`, `data_tbl_item_template`, `data_tbl_creature`, `data_tbl_map_creature`, `data_tbl_npc`, `data_tbl_sceneitem_instance`) e o guia histórico de 15/12/2014:
https://novidadesmagicampus.blogspot.com/2014/12/labirinto-chamas-do-abismo.html

## Fluxo confirmado

- Quest 5003, `Mở Nhiệm Vụ Liệt Diễm Thâm Uyên`, abre no NPC 200 (mapa 31) e orienta a equipe a procurar a Princesa Kamera no NPC 1559 (mapa 23, Phục Ma Cốc).
- A recompensa de quest 5003 é o item 2845, `Truyền Thuyết Thâm Uyên`; sua descrição manda encontrar o Emissário de Teletransporte do Abismo no Phục Ma Cốc para abrir a instância.
- NPC 1559 é o teletransportador/entrada. NPC 200 deve continuar no fluxo normal de abertura da missão; não deve mostrar diretamente o menu de entrada.
- A equipe precisa ter no mínimo três jogadores e todos precisam estar no nível 90 ou superior.
- O guia de 2014 confirma quatro andares e três dificuldades (fácil, médio, difícil); o HP dos monstros e chefes aumenta por dificuldade, mantendo a mesma sequência de missões.

## Missões originais cadastradas

| Quest | NPC | Andar | Objetivo descrito nos dados |
|---|---:|---:|---|
| 5185 | 1560 | 1 | Coletar 30 cristais 2825, com guardas durante a mineração |
| 5186 | 1568 | 2 | Derrotar patrulheiros e o chefe Carl |
| 5187 | 1570 | 3 | Derrotar 9 demônios de fogo e Mamun |
| 5188 | 1580 | 4 | Derrotar Abate; feiticeiros de fogo enfraquecem o chefe |

Criaturas correspondentes encontradas em `data_tbl_creature`:
- 957 Abate; 958 Mamun; 959 Carl.
- 960 Patrulheiro do andar 2; 961 Guarda do andar 1.
- 962 Demônio de Fogo do andar 3; 963 Feiticeiro de Fogo do andar 4.
- 964 Guarda-costas de Abate; 965 Ajudante de Mamun.
- 2825 Cristal Mágico (item coletável do primeiro andar).

## Lacunas encontradas nos dados atuais

- `data_tbl_quest_require` não contém objetivos para quests 5185–5188. Assim, os textos de missão existem, mas os objetivos estruturados não estão ligados.
- `data_tbl_map_creature` nos mapas 517–520 contém apenas os spawns genéricos 954, 955 e 956. As criaturas de missão 957–965 não têm registros de spawn nesses mapas.
- `data_tbl_sceneitem_instance` nos mapas 517–520 contém objetos cujo template é tipo 2001 (decorativo), não portais interativos tipo 3.
- NPCs 1560, 1568, 1570 e 1580 existem em cada andar, mas a tabela consultada não mostra NPCs/portais de transição entre os mapas.

## Consequência técnica

A instância privada e a persistência de execução podem ser construídas sem inventar conteúdo. Porém, a progressão real entre andares exige recuperar os pontos de transição originais (coordenadas/objetos/rotas) e configurar os spawns dos mobs e chefes. Não criar portais, posições de chefes, taxas de spawn ou recompensas por suposição. Os requisitos estruturados das quatro quests devem ser restaurados com os IDs confirmados acima e testados junto com o spawn/battle pipeline antes de ativar a dungeon completa.
