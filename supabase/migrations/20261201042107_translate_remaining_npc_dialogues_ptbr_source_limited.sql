UPDATE data.data_tbl_npc
SET name = CASE
 WHEN id=49 THEN 'Gerente de Indicações'
 WHEN id=192 THEN 'Pessoa Misteriosa'
 WHEN id=200 THEN 'Emissário de Abertura de Masmorras'
 WHEN id=248 THEN 'Ancião dos Envelopes da Sorte'
 WHEN id=274 THEN 'Loja de Armas Mark'
 WHEN id=280 THEN 'Loja de Mascotes Sun Li'
 WHEN id=283 THEN 'Administrador do Leilão'
 WHEN id=291 OR id=1992 THEN 'Loja de Armas Madoff'
 WHEN id=310 OR id=1766 THEN 'Mestre da Tribo Bandi'
 WHEN id=311 OR id=1765 THEN 'Mestre da Tribo Lingwu'
 WHEN id=312 OR id=1763 THEN 'Mestre da Tribo Liaoyun'
 WHEN id=377 THEN 'Pesquisador XX'
 WHEN id=1730 THEN 'Emissário da Pílula do Dragão'
 WHEN id=2515 THEN 'Emissário de Dongxuan'
 ELSE name END,
on_service_text = CASE
 WHEN id=49 THEN 'Jogadores de nível 30 ou superior podem formar um grupo e trazer jogadores de nível 20 ou inferior até aqui para estabelecer um vínculo de indicação. Atenção: depois de criado, esse vínculo não poderá ser desfeito temporariamente. Quando o jogador indicado atingir determinado nível, o indicador receberá... [texto original truncado na fonte]'
 WHEN id=192 THEN 'O terceiro andar é um círculo mágico que, segundo a lenda, foi criado por sacerdotes do Egito Antigo para impedir a entrada de invasores. Ele também segue uma regra: círculos mágicos semelhantes permitem viajar de um para outro…'
 WHEN id=200 THEN 'Minha responsabilidade é abrir as missões de exploração dos labirintos. Sempre que quiser desbloquear uma nova missão de labirinto, procure-me. Após a abertura, entregarei um item especial, que só pode ser recebido uma vez por dia e é necessário para... [texto original truncado na fonte]'
 WHEN id=248 THEN 'Entre 14 e 16 de fevereiro de 2010, jogadores de nível 30 ou superior poderão vir até mim diariamente para receber um envelope da sorte. Ele poderá conter certa quantidade de Cupons de Ouro, Fogos de Artifício Coloridos, Bombinhas e, para os mais sortudos, uma joia... [texto original truncado na fonte]'
 WHEN id=274 THEN 'Olá! Você é o Ali, da taverna? Onde está o hidromel que encomendei? Ah? Confundi você com outra pessoa? Desculpe! Vou me apresentar: sou Mark. O “ferreiro beberrão” é meu tio. Se precisar de algo, venha falar comigo. Você também não precisa... [texto original truncado na fonte]'
 WHEN id=280 THEN 'Olá! Bem-vindo à loja de mascotes de Dongxuan. Sou Sun Li e estou à sua disposição. Nossa loja vende itens relacionados a mascotes e fornece suprimentos para sua jornada e a de seus companheiros. É claro que criar e equipar mascotes também é uma arte... [texto original truncado na fonte]'
 WHEN id=283 THEN 'Olá! Sejam bem-vindos ao mercado de leilões de Dongxuan. Aqui você pode anunciar os itens que não utiliza para que outros jogadores interessados possam comprá-los. Assim, não precisa procurar compradores por toda parte nem se preocupar com... [texto original truncado na fonte]'
 WHEN id=291 OR id=1992 THEN 'Bem-vindo à loja de armas Madoff, na Cidade dos Elfos! Sou Madoff, o ferreiro. Minha habilidade não se compara à de Mark, mas utilizo minérios especiais da Cidade dos Elfos, que são refinados e laminados para produzir equipamentos... [texto original truncado na fonte]'
 WHEN id=310 OR id=1766 THEN 'Esta é a Tribo Bandi, a leste da Planície Guang. Somos uma tribo antiga, com centenas de anos de história, conhecida em todo o continente por nosso conhecimento em construção, carpintaria e exploração geológica. Junto às outras seis grandes tribos, fundamos Dongxuan. Nossa região fica... [texto original truncado na fonte]'
 WHEN id=311 OR id=1765 THEN 'Bem-vindo à Tribo Lingwu. Somos uma tribo antiga, uma das seis grandes tribos. Nossa comunidade valoriza a etiqueta e o conhecimento de ervas medicinais, além de ensinar técnicas de cura e suporte, sendo muito respeitada. Desde tempos antigos, estamos... [texto original truncado na fonte]'
 WHEN id=312 OR id=1763 THEN 'Bem-vindo à terra sagrada da boa comida e da essência da arte musical: a Tribo Liaoyun. Aqui se reúnem pessoas apaixonadas pela arte e pela música. Nossa história está ligada ao surgimento da música no Continente Wuyou... [texto original truncado na fonte]'
 WHEN id=377 THEN 'Sou o pesquisador XX. Você acha estranho esse nome? Às vezes também acho, mas não concorda que XX soa muito interessante? XX representa o universo e todas as coisas do mundo. Quando compreender o verdadeiro significado dessa expressão, poderá pesquisar comigo... [texto original truncado na fonte]'
 WHEN id=1730 THEN 'O Festival da Pílula do Dragão está prestes a começar, mas as pílulas ainda não estão prontas! Como o tempo está se esgotando, procure o Rei Dragão e traga os materiais necessários para fabricar as Pílulas do Dragão!\n\nAtenção: durante as missões do Livro de Encontros com Monstros ou do Livro sem Encontros com Inimigos, não... [texto original truncado na fonte]'
 WHEN id=2515 THEN 'Dongxuan é meu lar, e Bối Tư é a pessoa mais grandiosa!'
 ELSE on_service_text END
WHERE id IN (49,192,200,248,274,280,283,291,310,311,312,377,1730,1763,1765,1766,1992,2515);