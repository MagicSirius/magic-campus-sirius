-- Sincroniza a tradução PT-BR aprovada com o catálogo runtime e o catálogo de tradução.
-- IDs, atributos, habilidades iniciais, itens e códigos visuais permanecem inalterados.
BEGIN;

UPDATE data.data_tbl_class
SET
  name = 'Soldado Engenheiro',
  class_description = 'Características: |Defesa excepcional, vitalidade extremamente alta e ataques de sacrifício.|Apresentação: |O Soldado Engenheiro é o grande escudo da equipe. Possui poderosos atributos de ataque e defesa física, superiores aos de outras raças. Costuma utilizar um enorme martelo e um escudo que ele mesmo fabrica, formando uma barreira para proteger os aliados que estão atrás.',
  description_male = 'Um rapaz honesto e sincero, que acredita que, por meio do próprio esforço, pode proporcionar uma vida plena e feliz às pessoas ao seu redor.',
  description_female = 'Ela é uma jovem trabalhadora e bondosa. Para ela, explorar o mundo selvagem e observar os fenômenos da vida é extremamente interessante. Ao prestar atenção aos pequenos detalhes do cotidiano, descobriu maneiras pelas quais as pessoas podem conviver e, assim, encontrar seu próprio caminho de desenvolvimento.',
  school_description = 'O Clã Terra Banhada valoriza o desenvolvimento do discernimento e o estudo da engenharia e da construção, sendo conhecido como uma escola de Engenheiros de Construção. Seus discípulos aplicam os conhecimentos de engenharia no cotidiano e possuem sólida formação teórica e grande habilidade prática. Durante o treinamento, desenvolvem um estilo próprio de agir, que também levam para os combates.'
WHERE id = 1;

UPDATE data.class_translations_pt_br
SET
  name_pt = 'Soldado Engenheiro',
  class_description_pt = 'Características: |Defesa excepcional, vitalidade extremamente alta e ataques de sacrifício.|Apresentação: |O Soldado Engenheiro é o grande escudo da equipe. Possui poderosos atributos de ataque e defesa física, superiores aos de outras raças. Costuma utilizar um enorme martelo e um escudo que ele mesmo fabrica, formando uma barreira para proteger os aliados que estão atrás.',
  description_male_pt = 'Um rapaz honesto e sincero, que acredita que, por meio do próprio esforço, pode proporcionar uma vida plena e feliz às pessoas ao seu redor.',
  description_female_pt = 'Ela é uma jovem trabalhadora e bondosa. Para ela, explorar o mundo selvagem e observar os fenômenos da vida é extremamente interessante. Ao prestar atenção aos pequenos detalhes do cotidiano, descobriu maneiras pelas quais as pessoas podem conviver e, assim, encontrar seu próprio caminho de desenvolvimento.',
  school_description_pt = 'O Clã Terra Banhada valoriza o desenvolvimento do discernimento e o estudo da engenharia e da construção, sendo conhecido como uma escola de Engenheiros de Construção. Seus discípulos aplicam os conhecimentos de engenharia no cotidiano e possuem sólida formação teórica e grande habilidade prática. Durante o treinamento, desenvolvem um estilo próprio de agir, que também levam para os combates.',
  translation_status = 'reviewed',
  translated_at = now()
WHERE class_id = 1;

UPDATE data.data_tbl_class
SET
  name = 'Músico Espiritual',
  class_description = 'Características: |Controle, inversão do poder e ataques mágicos.|Apresentação: |Eles dominam a essência da música e utilizam o violino para controlar os adversários. Com mãos habilidosas, produzem melodias capazes de encantar qualquer pessoa. No campo de batalha, atuam como estrategistas e podem transformar confrontos difíceis em desafios muito mais simples.',
  description_male = 'Embora tenha uma personalidade um pouco reservada, ele sempre se preocupa com os mais frágeis e canta para confortá-los. Como um verdadeiro artista, age com serenidade e elegância, transmitindo uma sensação de transcendência.',
  description_female = 'Ela é uma jovem romântica, apaixonada pelo violino, ágil, organizada e muito inteligente. Seu maior objetivo é se tornar uma grande mestre da interpretação musical e criar um instrumento completamente novo.',
  school_description = 'O Clã Liú Yun é a principal família musical de Dong Huyen. Seus membros possuem extraordinário talento artístico e buscam elevar a música ao mais alto nível, encontrando mistérios infinitos em cada som. Para eles, a música é uma forma de compreender a vida. Seus discípulos são puros de coração e sensíveis em relação aos sonhos e ao futuro.'
WHERE id = 2;

UPDATE data.class_translations_pt_br
SET
  name_pt = 'Músico Espiritual',
  class_description_pt = 'Características: |Controle, inversão do poder e ataques mágicos.|Apresentação: |Eles dominam a essência da música e utilizam o violino para controlar os adversários. Com mãos habilidosas, produzem melodias capazes de encantar qualquer pessoa. No campo de batalha, atuam como estrategistas e podem transformar confrontos difíceis em desafios muito mais simples.',
  description_male_pt = 'Embora tenha uma personalidade um pouco reservada, ele sempre se preocupa com os mais frágeis e canta para confortá-los. Como um verdadeiro artista, age com serenidade e elegância, transmitindo uma sensação de transcendência.',
  description_female_pt = 'Ela é uma jovem romântica, apaixonada pelo violino, ágil, organizada e muito inteligente. Seu maior objetivo é se tornar uma grande mestre da interpretação musical e criar um instrumento completamente novo.',
  school_description_pt = 'O Clã Liú Yun é a principal família musical de Dong Huyen. Seus membros possuem extraordinário talento artístico e buscam elevar a música ao mais alto nível, encontrando mistérios infinitos em cada som. Para eles, a música é uma forma de compreender a vida. Seus discípulos são puros de coração e sensíveis em relação aos sonhos e ao futuro.',
  translation_status = 'reviewed',
  translated_at = now()
WHERE class_id = 2;

UPDATE data.data_tbl_class
SET
  name = 'Médico da Felicidade',
  class_description = 'Características: |Fortalecimento, purificação e recuperação de energia.|Apresentação: |O Médico da Felicidade é essencial para qualquer equipe. Domina técnicas de cura e recuperação. Um médico sereno e concentrado é capaz de utilizar os métodos de tratamento mais poderosos.',
  description_male = 'Conhecido como o rapaz mais perfeito de Dong Huyen, possui um talento extraordinário para a cura. Seu sorriso constante, chamado de “Sorriso do Anjo”, conquistou inúmeras admiradoras por toda a região.',
  description_female = 'Ela adora contos de fadas e possui uma personalidade inocente. Quando encontra um problema complicado, sua expressão fica adoravelmente confusa. É especialista em técnicas de cura e, por isso, representa um membro indispensável para qualquer equipe.',
  school_description = 'O Clã Linh Vũ tem a elegância e a etiqueta como princípios fundamentais na formação de seus membros. Por isso, seus discípulos falam com gentileza e agem com humildade e respeito. Esse estilo de vida desperta neles uma afinidade natural com a poesia. Durante as batalhas, sua serenidade transmite confiança e tranquilidade a todos.'
WHERE id = 3;

UPDATE data.class_translations_pt_br
SET
  name_pt = 'Médico da Felicidade',
  class_description_pt = 'Características: |Fortalecimento, purificação e recuperação de energia.|Apresentação: |O Médico da Felicidade é essencial para qualquer equipe. Domina técnicas de cura e recuperação. Um médico sereno e concentrado é capaz de utilizar os métodos de tratamento mais poderosos.',
  description_male_pt = 'Conhecido como o rapaz mais perfeito de Dong Huyen, possui um talento extraordinário para a cura. Seu sorriso constante, chamado de “Sorriso do Anjo”, conquistou inúmeras admiradoras por toda a região.',
  description_female_pt = 'Ela adora contos de fadas e possui uma personalidade inocente. Quando encontra um problema complicado, sua expressão fica adoravelmente confusa. É especialista em técnicas de cura e, por isso, representa um membro indispensável para qualquer equipe.',
  school_description_pt = 'O Clã Linh Vũ tem a elegância e a etiqueta como princípios fundamentais na formação de seus membros. Por isso, seus discípulos falam com gentileza e agem com humildade e respeito. Esse estilo de vida desperta neles uma afinidade natural com a poesia. Durante as batalhas, sua serenidade transmite confiança e tranquilidade a todos.',
  translation_status = 'reviewed',
  translated_at = now()
WHERE class_id = 3;

UPDATE data.data_tbl_class
SET
  name = 'Atirador Mágico',
  class_description = 'Características: |Ataques de longo alcance, dano em múltiplos alvos e poder mágico extraordinário.|Apresentação: |O Atirador Mágico possui uma capacidade excepcional de ataque mágico. Utiliza um poder de fogo devastador para dominar completamente o campo de batalha. Para ele, distância e quantidade de inimigos não são obstáculos: seu primeiro disparo pode resolver tudo @_@.',
  description_male = 'Um fanático por ciência e colecionador de modelos mecânicos. É, sem dúvida, alguém bastante peculiar em Dong Huyen, mas também muito popular. Normalmente é sério e reservado; porém, quando encontra um assunto que desperta seu interesse, sua personalidade muda completamente.',
  description_female = 'Ela é apaixonada por ciência e dedica-se ao estudo de armas de fogo e mecanismos. Passa boa parte dos dias em seu laboratório, desenvolvendo novas armas. Considera conversas uma “perda de tempo”, raramente fala mais de dez frases por dia e sempre prioriza a eficiência. É uma verdadeira beleza de coração frio.',
  school_description = 'O Clã Céu Celestial busca desvendar os mistérios da fantasia e dedica-se à pesquisa do universo desconhecido. Seus discípulos utilizam inteligência e perspicácia para compreender e resolver problemas. São sonhadores determinados e fiéis às próprias convicções, mantendo a razão e a calma mesmo nos momentos mais difíceis.'
WHERE id = 4;

UPDATE data.class_translations_pt_br
SET
  name_pt = 'Atirador Mágico',
  class_description_pt = 'Características: |Ataques de longo alcance, dano em múltiplos alvos e poder mágico extraordinário.|Apresentação: |O Atirador Mágico possui uma capacidade excepcional de ataque mágico. Utiliza um poder de fogo devastador para dominar completamente o campo de batalha. Para ele, distância e quantidade de inimigos não são obstáculos: seu primeiro disparo pode resolver tudo @_@.',
  description_male_pt = 'Um fanático por ciência e colecionador de modelos mecânicos. É, sem dúvida, alguém bastante peculiar em Dong Huyen, mas também muito popular. Normalmente é sério e reservado; porém, quando encontra um assunto que desperta seu interesse, sua personalidade muda completamente.',
  description_female_pt = 'Ela é apaixonada por ciência e dedica-se ao estudo de armas de fogo e mecanismos. Passa boa parte dos dias em seu laboratório, desenvolvendo novas armas. Considera conversas uma “perda de tempo”, raramente fala mais de dez frases por dia e sempre prioriza a eficiência. É uma verdadeira beleza de coração frio.',
  school_description_pt = 'O Clã Céu Celestial busca desvendar os mistérios da fantasia e dedica-se à pesquisa do universo desconhecido. Seus discípulos utilizam inteligência e perspicácia para compreender e resolver problemas. São sonhadores determinados e fiéis às próprias convicções, mantendo a razão e a calma mesmo nos momentos mais difíceis.',
  translation_status = 'reviewed',
  translated_at = now()
WHERE class_id = 4;

UPDATE data.data_tbl_class
SET
  name = 'Caçador do Sol',
  class_description = 'Características: |Captura de mascotes em velocidade excepcional e ataques físicos.|Apresentação: |O Caçador do Sol é uma das raças com maior vitalidade. Com grande habilidade para domesticar mascotes e movimentos ágeis, consegue romper facilmente as formações inimigas. Em uma equipe, atua como a ponta de lança do ataque. Ignorar a presença de um caçador pode levar qualquer grupo à derrota.',
  description_male = 'É o primeiro treinador especializado em domesticar feras do continente Wuyou. Determinado e cheio de energia, demonstra grande resistência nos combates. Treina intensamente com seus mascotes em ambientes selvagens para se tornar o maior treinador do continente.',
  description_female = 'Ela dedica sua vida a domesticar e proteger mascotes. Durante as batalhas, utiliza sua própria força para conquistar vantagem e lutar pela vitória ao lado de seus adoráveis companheiros.',
  school_description = 'O Clã Floresta Misteriosa utiliza diferentes práticas físicas para desenvolver o potencial humano. Ao longo de seus estudos, criou técnicas especiais de combate baseadas nos princípios do movimento corporal. Seus discípulos possuem força física extraordinária e grande talento natural. Compreendem e controlam forças com precisão, identificando brechas nos adversários para desferir golpes decisivos.'
WHERE id = 5;

UPDATE data.class_translations_pt_br
SET
  name_pt = 'Caçador do Sol',
  class_description_pt = 'Características: |Captura de mascotes em velocidade excepcional e ataques físicos.|Apresentação: |O Caçador do Sol é uma das raças com maior vitalidade. Com grande habilidade para domesticar mascotes e movimentos ágeis, consegue romper facilmente as formações inimigas. Em uma equipe, atua como a ponta de lança do ataque. Ignorar a presença de um caçador pode levar qualquer grupo à derrota.',
  description_male_pt = 'É o primeiro treinador especializado em domesticar feras do continente Wuyou. Determinado e cheio de energia, demonstra grande resistência nos combates. Treina intensamente com seus mascotes em ambientes selvagens para se tornar o maior treinador do continente.',
  description_female_pt = 'Ela dedica sua vida a domesticar e proteger mascotes. Durante as batalhas, utiliza sua própria força para conquistar vantagem e lutar pela vitória ao lado de seus adoráveis companheiros.',
  school_description_pt = 'O Clã Floresta Misteriosa utiliza diferentes práticas físicas para desenvolver o potencial humano. Ao longo de seus estudos, criou técnicas especiais de combate baseadas nos princípios do movimento corporal. Seus discípulos possuem força física extraordinária e grande talento natural. Compreendem e controlam forças com precisão, identificando brechas nos adversários para desferir golpes decisivos.',
  translation_status = 'reviewed',
  translated_at = now()
WHERE class_id = 5;

UPDATE data.data_tbl_class
SET
  name = 'Lutador Artista',
  class_description = 'Características: |Ataques físicos contínuos contra múltiplos alvos e poder físico extraordinário.|Apresentação: |O Lutador Artista é herdeiro da essência das artes marciais e funciona como um poderoso escudo para a equipe. Com entusiasmo e espírito de combate, costuma avançar para a linha de frente.',
  description_male = 'Possui um espírito heroico e um temperamento um pouco teimoso. Após um treinamento rigoroso, aproxima-se cada vez mais da maestria das artes marciais. Não tolera injustiças e está sempre disposto a ajudar quem precisa.',
  description_female = 'Ela é apaixonada por combates e demonstra uma coragem que muitas vezes lembra a de um guerreiro. Está sempre pronta para proteger os mais fracos e enfrentar injustiças. Apesar de sua força, deseja secretamente encontrar alguém que também cuide dela. Seu maior talento é a agilidade e a precisão dos movimentos.',
  school_description = 'O Clã Fogo Fluido é uma terra lendária que revela grandes heróis e acolhe discípulos dedicados ao domínio de espadas e lâminas. Todos os que veneram as artes marciais sonham em ingressar nesse clã e seguir o caminho da justiça. Ao entrar, cada discípulo assume a responsabilidade pelo próprio crescimento: é preciso treinar, lutar e superar dificuldades para alcançar a verdadeira excelência.'
WHERE id = 6;

UPDATE data.class_translations_pt_br
SET
  name_pt = 'Lutador Artista',
  class_description_pt = 'Características: |Ataques físicos contínuos contra múltiplos alvos e poder físico extraordinário.|Apresentação: |O Lutador Artista é herdeiro da essência das artes marciais e funciona como um poderoso escudo para a equipe. Com entusiasmo e espírito de combate, costuma avançar para a linha de frente.',
  description_male_pt = 'Possui um espírito heroico e um temperamento um pouco teimoso. Após um treinamento rigoroso, aproxima-se cada vez mais da maestria das artes marciais. Não tolera injustiças e está sempre disposto a ajudar quem precisa.',
  description_female_pt = 'Ela é apaixonada por combates e demonstra uma coragem que muitas vezes lembra a de um guerreiro. Está sempre pronta para proteger os mais fracos e enfrentar injustiças. Apesar de sua força, deseja secretamente encontrar alguém que também cuide dela. Seu maior talento é a agilidade e a precisão dos movimentos.',
  school_description_pt = 'O Clã Fogo Fluido é uma terra lendária que revela grandes heróis e acolhe discípulos dedicados ao domínio de espadas e lâminas. Todos os que veneram as artes marciais sonham em ingressar nesse clã e seguir o caminho da justiça. Ao entrar, cada discípulo assume a responsabilidade pelo próprio crescimento: é preciso treinar, lutar e superar dificuldades para alcançar a verdadeira excelência.',
  translation_status = 'reviewed',
  translated_at = now()
WHERE class_id = 6;

DO $$
DECLARE
  runtime_count integer;
  translation_count integer;
BEGIN
  SELECT count(*) INTO runtime_count
  FROM data.data_tbl_class
  WHERE id BETWEEN 1 AND 6
    AND name IN ('Soldado Engenheiro', 'Músico Espiritual', 'Médico da Felicidade', 'Atirador Mágico', 'Caçador do Sol', 'Lutador Artista')
    AND class_description LIKE 'Características: |%|Apresentação: |%';

  SELECT count(*) INTO translation_count
  FROM data.class_translations_pt_br
  WHERE class_id BETWEEN 1 AND 6
    AND translation_status = 'reviewed';

  IF runtime_count <> 6 THEN
    RAISE EXCEPTION 'Esperadas 6 classes runtime traduzidas no formato do cliente; encontradas %', runtime_count;
  END IF;
  IF translation_count <> 6 THEN
    RAISE EXCEPTION 'Esperadas 6 traduções revisadas; encontradas %', translation_count;
  END IF;
END $$;

COMMIT;
