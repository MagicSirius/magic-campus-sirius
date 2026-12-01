UPDATE data.data_tbl_npc
SET name = CASE
 WHEN id=819 THEN 'Portal para o 5º Andar'
 WHEN id=820 THEN 'Espírito do Trabalhador'
 WHEN id=821 THEN 'Bandido do Lago'
 WHEN id=822 THEN 'Carapaça de Cristal (Nv. 56)'
 WHEN id=823 THEN 'Gigante Demoníaco (Nv. 60)'
 WHEN id=824 THEN 'Estrela-do-Mar Sugadora de Almas (Nv. 65)'
 WHEN id=825 THEN 'Demônio Ancestral (Nv. 70)'
 WHEN id=826 THEN 'Abelha Venenosa Jiuli (Nv. 75)'
 WHEN id=827 THEN 'Deus da Fúria (Nv. 75)'
 WHEN id=828 THEN 'Tigre Demoníaco do Reino das Trevas (Nv. 80)'
 WHEN id=829 THEN 'Deus da Guerra do Palácio de Gelo (Nv. 85)'
 WHEN id=830 OR id=837 OR id=844 THEN 'Dragão do Vento Oculto'
 WHEN id=831 OR id=838 OR id=845 THEN 'Dragão Abalador da Terra'
 WHEN id=832 OR id=839 OR id=846 THEN 'Dragão das Águas'
 WHEN id=833 OR id=840 OR id=847 THEN 'Dragão da Chama Estelar'
 WHEN id=834 OR id=841 OR id=848 THEN 'Dragão das Asas Luminosas'
 WHEN id=835 OR id=842 OR id=849 THEN 'Dragão da Noite Sombria'
 WHEN id=836 OR id=843 OR id=850 THEN 'Dragão Sagrado'
 ELSE name END,
on_service_text = CASE WHEN id=821 THEN 'Não me incomode!' ELSE on_service_text END
WHERE id IN (819,820,821,822,823,824,825,826,827,828,829,830,831,832,833,834,835,836,837,838,839,840,841,842,843,844,845,846,847,848,849,850);