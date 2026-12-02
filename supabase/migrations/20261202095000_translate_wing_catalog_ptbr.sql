-- PT-BR wing catalog and color-consistent equipment quality prefixes.
-- Only text fields are changed; all wing stats, requirements and visual IDs are preserved.
UPDATE data.data_tbl_equipt_template
SET name = CASE id
    WHEN 1674 THEN 'Asas de Teste'
    WHEN 1675 THEN 'Asas da Luz'
    WHEN 1676 THEN 'Asas de Anjo'
    WHEN 1677 THEN 'Asas de Demônio'
    WHEN 1678 THEN 'Asas do Céu Azul'
    WHEN 1681 THEN 'Asas do Deus da Guerra'
    WHEN 1911 THEN 'Asas Douradas do Deus da Guerra'
    WHEN 1923 THEN 'Asas de Pavão Azul'
    WHEN 1930 THEN 'Asas de Pavão Vermelho'
    WHEN 1931 THEN 'Asas da Raposa-Pavão Dourada'
    ELSE name END,
description = CASE id
    WHEN 1674 THEN 'Asas lendárias de origem desconhecida.'
    WHEN 1675 THEN 'Abra suas asas e voe livremente!'
    WHEN 1676 THEN 'Asas angelicais que concedem bênçãos.'
    WHEN 1677 THEN 'Asas que carregam a aparência e a essência maligna dos demônios.'
    WHEN 1678 THEN 'Asas que representam o espírito do Continente Wuyou.'
    WHEN 1681 THEN 'A essência da liberdade e da coragem do continente, levando consigo o sonho de alcançar os céus.'
    WHEN 1911 THEN 'Asas surgidas na Antiguidade, que carregam um poder misterioso.'
    WHEN 1923 THEN 'Asas de pavão azul.'
    WHEN 1930 THEN 'Asas de pavão vermelho.'
    WHEN 1931 THEN 'Asas da raposa-pavão dourada.'
    ELSE description END,
info = CASE id
    WHEN 1674 THEN 'Aumenta os atributos do personagem e do mascote.'
    WHEN 1675 THEN 'Aumenta os atributos do personagem e do mascote.'
    WHEN 1676 THEN 'Aumenta os atributos do personagem e do mascote.'
    WHEN 1677 THEN 'Aumenta os atributos do personagem e do mascote.'
    WHEN 1678 THEN 'Aumenta os atributos do personagem e do mascote.'
    WHEN 1681 THEN 'Aumenta os atributos do personagem e do mascote.'
    WHEN 1911 THEN 'Aumenta simultaneamente os atributos do personagem e do mascote.'
    WHEN 1923 THEN 'Aumenta simultaneamente os atributos do personagem e do mascote.'
    WHEN 1930 THEN 'Aumenta simultaneamente os atributos do personagem e do mascote.'
    WHEN 1931 THEN 'Aumenta simultaneamente os atributos do personagem e do mascote.'
    ELSE info END
WHERE id IN (1674,1675,1676,1677,1678,1681,1911,1923,1930,1931)
  AND kind = 13;
