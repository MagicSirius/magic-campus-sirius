UPDATE data.data_tbl_npc
SET name = CASE
 WHEN id=2265 THEN 'Deus da Guerra'
 WHEN id=2266 THEN 'Deus Demônio'
 WHEN id=2267 THEN 'Deus Maligno'
 WHEN id=2268 THEN 'Deus da Morte'
 WHEN id=2269 THEN 'Rei Demônio'
 WHEN id=2270 THEN 'Deus Maligno'
 WHEN id=2271 THEN 'Demônio de Pedra'
 WHEN id=2272 THEN 'Avatar'
 WHEN id=2273 THEN 'Rei Atula'
 WHEN id=2274 THEN 'Solomon'
 WHEN id=2275 THEN 'Mehdi Urboss'
 WHEN id=2276 THEN 'Solomon — Missão de Mestre'
 WHEN id=2277 THEN 'Guerra Demoníaca — Missão de Especialista'
 WHEN id=2279 THEN 'Comerciante de Ano-Novo'
 WHEN id=2280 THEN 'Emissário da Reunião'
 WHEN id=2281 THEN 'Irmão Mais Velho da Tribo Bandi'
 WHEN id=2282 THEN 'Irmã Mais Velha da Tribo Liaoyun'
 WHEN id=2283 THEN 'Irmã Mais Velha da Tribo Lingwu'
 WHEN id=2284 THEN 'Irmão Mais Velho da Tribo Tianqiong'
 WHEN id=2285 THEN 'Irmã Mais Velha da Tribo Xuanlin'
 WHEN id=2286 THEN 'Irmão Mais Velho da Tribo Liuhuo'
 WHEN id=2287 THEN 'Baú da Reunião'
 ELSE name END,
on_service_text = CASE
 WHEN id=2276 OR id=2277 THEN 'Se não tiver nada para resolver, não venha me procurar.'
 WHEN id=2279 THEN 'Nossa loja vende tesouros que não podem ser encontrados no shopping! Aceitamos apenas ouro e funcionamos por tempo limitado durante o evento de aniversário. Aproveite enquanto há tempo!'
 WHEN id=2280 THEN 'Esta missão só pode ser concluída uma vez por dia. O evento termina às 23h59 do dia 7 de junho. Divirtam-se!'
 ELSE on_service_text END
WHERE id IN (2265,2266,2267,2268,2269,2270,2271,2272,2273,2274,2275,2276,2277,2279,2280,2281,2282,2283,2284,2285,2286,2287);