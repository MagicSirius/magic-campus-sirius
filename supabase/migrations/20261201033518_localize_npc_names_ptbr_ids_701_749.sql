UPDATE data.data_tbl_npc
SET name = CASE
 WHEN id=701 THEN 'Caixote de Carga'
 WHEN id=706 THEN 'Galo Arco-Íris (Nv. 5)'
 WHEN id=707 THEN 'Coelho Dentuço Furioso (Nv. 10)'
 WHEN id=708 THEN 'Ancião Monstro da Montanha (Nv. 15)'
 WHEN id=709 THEN 'Rei Demônio Octogonal (Nv. 20)'
 WHEN id=710 THEN 'Estrategista Cabeça de Cão (Nv. 20)'
 WHEN id=711 THEN 'Instrutor Wo (Nv. 30)'
 WHEN id=712 THEN 'Árvore Ancestral Demoníaca (Nv. 30)'
 WHEN id=713 THEN 'Urso da Neve Feroz (Nv. 25)'
 WHEN id=714 THEN 'Deus da Guerra Lobo (Nv. 35)'
 WHEN id=715 THEN 'Urso Negro (Nv. 45)'
 WHEN id=716 THEN 'Rei dos Felinos (Nv. 35)'
 WHEN id=717 THEN 'Cogumelo Demoníaco Carmesim (Nv. 40)'
 WHEN id=718 THEN 'Rei Yaksha (Nv. 45)'
 WHEN id=719 THEN 'Flor Demoníaca Vampírica (Nv. 40)'
 WHEN id BETWEEN 722 AND 732 THEN 'Soldado Raso do Monte Negro'
 WHEN id BETWEEN 733 AND 743 THEN 'Guerreiro do Monte Negro'
 WHEN id BETWEEN 744 AND 749 THEN 'General de Guerra do Monte Negro'
 ELSE name END,
on_service_text = CASE WHEN id=701 THEN 'Um baú comum. Pelo menos, é o que parece por fora…' ELSE on_service_text END
WHERE id IN (701,706,707,708,709,710,711,712,713,714,715,716,717,718,719,722,723,724,725,726,727,728,729,730,731,732,733,734,735,736,737,738,739,740,741,742,743,744,745,746,747,748,749);