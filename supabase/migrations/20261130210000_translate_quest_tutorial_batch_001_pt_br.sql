-- Magic Campus Sirius: primeira leva de localização de missões para PT-BR.
-- Somente campos textuais são alterados; IDs, requisitos, NPCs, scripts e recompensas permanecem intactos.
BEGIN;

UPDATE data.data_tbl_quest AS q
SET name = v.name,
    info = v.info,
    start_text = v.start_text,
    complete_text = v.complete_text
FROM (VALUES
  (1,
   'Início do Treinamento',
   'Vá falar com o Chefe da Vila Xuất Vân.',
   'Boas-vindas à bela Vila Xuất Vân! Sou o instrutor de vocês. Esta é sua primeira missão. Clique no ícone de Missões, na parte inferior da tela, ou pressione Q para abrir a interface de missões e consultar suas tarefas. Clique no nome de um NPC na lista para encontrar o caminho até ele automaticamente. Crie o hábito de consultar suas missões!',
   'Muito bem! Seja bem-vindo. A loja de armas que você procura fica logo ali em cima!'),
  (2,
   'Recebendo Equipamentos',
   'Vá falar com o Proprietário da Loja de Equipamentos para aprender o básico sobre equipamentos.',
   'Quanto melhor o equipamento, menor será o dano recebido quando você for atacado. Antes de enfrentar os monstros, você precisa... Espere, ainda não terminei! Abra sua mochila e clique duas vezes nos equipamentos que acabei de lhe dar para vesti-los!',
   'Você mesmo pode fabricar todos os equipamentos raros!'),
  (3,
   'Recebendo uma Arma',
   'Vá falar com A Nhĩ para receber sua arma. Depois, abra a mochila e clique duas vezes nela para equipá-la.',
   'No Continente da Liberdade, para derrotar o Grande Demônio, você precisa possuir uma arma dourada excepcional. Está pronto para partir em busca dessa arma lendária?',
   'Aqui está uma arma para iniciantes. Abra sua mochila e clique duas vezes nela para equipá-la!'),
  (4,
   'Recebendo um Mascote',
   'Mỹ Mỹ, da Loja de Mascotes, tem um presente para você. Vá encontrá-la!',
   'Os mascotes são seus melhores aliados! Os monstros do Continente da Liberdade podem ser capturados e treinados para se tornarem mascotes. Durante o combate, clique no botão Capturar para tentar capturar um monstro. Quanto menor for o HP dele, maiores serão suas chances!',
   'Durante o combate, clique no botão Capturar e depois no monstro para tentar capturá-lo. Lembre-se: quanto menor for o HP do monstro, maiores serão suas chances!'),
  (6,
   'Recebendo uma Arma',
   'Vá falar com A Nhĩ para receber sua arma. Depois, abra a mochila e clique duas vezes nela para equipá-la.',
   'No Continente da Liberdade, para derrotar o Grande Demônio, você precisa possuir uma arma dourada excepcional. Está pronto para partir em busca dessa arma lendária?',
   'Aqui está uma arma para iniciantes. Abra sua mochila e clique duas vezes nela para equipá-la!'),
  (15,
   'Aprendendo sobre Mascotes',
   'Vá falar com Tôn Lệ, proprietária da Loja de Mascotes. Ela quer ensinar a você alguns conhecimentos básicos sobre mascotes.',
   'Já apresentamos os conhecimentos básicos sobre equipamentos. Agora vou ensinar algo um pouco mais avançado. Vá falar com Tôn Lệ, proprietária da Loja de Mascotes, para aprender os fundamentos sobre mascotes. É claro que você também receberá algumas recompensas!',
   'Muito bem! Vamos começar!'),
  (19,
   'Partida para a Cidade Dong Huyen',
   'Vá até a Cidade Dong Huyen e apresente-se ao Chefe da Família Bối Tư.',
   'Ha ha! Você já chegou ao nível 10! Aqui está seu certificado. Com ele, poderá ir à Cidade Dong Huyen e se apresentar ao Chefe da Família Bối Tư. Ele ensinará muitos outros conhecimentos a você.',
   'Ha ha! Sejam bem-vindos à Cidade Dong Huyen!'),
  (23,
   'Orientações do Chefe da Família',
   'Procure Ryan para aprender a se teletransportar.',
   'Você pode pedir a Ryan que ensine como funciona o teletransporte. Ele está bem aqui ao meu lado.',
   'É um prazer conhecer você!'),
  (24,
   'Aprendendo a se Teletransportar — Linh Vu',
   'Escolha a família para a qual deseja se teletransportar.',
   'Sou Ryan e sou responsável por transportar pessoas entre as cidades e as famílias. Porém, meu poder de teletransporte é limitado nas áreas selvagens; nesses lugares, você terá que ir por conta própria.
Naturalmente, se tiver um Passe da Liberdade, poderá viajar para qualquer lugar. Agora escolha sua família e eu levarei você até lá.',
   'Sejam bem-vindos à Família Linh Vu!'),
  (25,
   'Aprendendo a se Teletransportar — Lieu Van',
   'Escolha a família para a qual deseja se teletransportar.',
   'Sou Ryan e sou responsável por transportar pessoas entre as cidades e as famílias. Porém, meu poder de teletransporte é limitado nas áreas selvagens; nesses lugares, você terá que ir por conta própria.
Naturalmente, se tiver um Passe da Liberdade, poderá viajar para qualquer lugar. Agora escolha sua família e eu levarei você até lá.',
   'Sejam bem-vindos à Família Lieu Van!'),
  (26,
   'Aprendendo a se Teletransportar — Huyen Lam',
   'Escolha a família para a qual deseja se teletransportar.',
   'Sou Ryan e sou responsável por transportar pessoas entre as cidades e as famílias. Porém, meu poder de teletransporte é limitado nas áreas selvagens; nesses lugares, você terá que ir por conta própria.
Naturalmente, se tiver um Passe da Liberdade, poderá viajar para qualquer lugar. Agora escolha sua família e eu levarei você até lá.',
   'Sejam bem-vindos à Família Huyen Lam!'),
  (27,
   'Aprendendo a se Teletransportar — Thien Khung',
   'Escolha a família para a qual deseja se teletransportar.',
   'Sou Ryan e sou responsável por transportar pessoas entre as cidades e as famílias. Porém, meu poder de teletransporte é limitado nas áreas selvagens; nesses lugares, você terá que ir por conta própria.
Naturalmente, se tiver um Passe da Liberdade, poderá viajar para qualquer lugar. Agora escolha sua família e eu levarei você até lá.',
   'Sejam bem-vindos à Família Thien Khung!'),
  (28,
   'Aprendendo a se Teletransportar — Luu Hoa',
   'Escolha a família para a qual deseja se teletransportar.',
   'Sou Ryan e sou responsável por transportar pessoas entre as cidades e as famílias. Porém, meu poder de teletransporte é limitado nas áreas selvagens; nesses lugares, você terá que ir por conta própria.
Naturalmente, se tiver um Passe da Liberdade, poderá viajar para qualquer lugar. Agora escolha sua família e eu levarei você até lá.',
   'Sejam bem-vindos à Família Luu Hoa!')
) AS v(id, name, info, start_text, complete_text)
WHERE q.id = v.id;

COMMIT;
