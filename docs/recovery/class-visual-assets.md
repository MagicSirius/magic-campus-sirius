# Recuperação dos visuais originais das classes

Data da auditoria: 2026-12-02  
Repositório: `MagicSirius/magic-campus-sirius`  
Escopo: inventário e validação de recursos; **nenhum recurso publicado foi substituído**.

## Resultado

- 6 classes verificadas.
- 12 retratos grandes (masculino/feminino) encontrados no cache e visualizados.
- 12 modelos principais SWF encontrados no cache.
- 12 modelos alternativos SWF (`resCodeMale2` / `resCodeFemale2`) encontrados no cache.
- Total: 36 recursos referenciados nesta auditoria.
- Nenhum deploy realizado.

## Como o cliente utiliza os campos

A extração do SWF original confirma:
- `CharSelectCanvas` escolhe `resCodeMale` ou `resCodeFemale` conforme o gênero e carrega `largeImgMale` ou `largeImgFemale` para o retrato grande.
- `ClassHeadCanvas` carrega os ícones por `iconCodeMale` e `iconCodeFemale`.
- A visualização do personagem usa `resCode` para buscar o modelo SWF.
- Os caminhos são resolvidos pelo `UrlUtil.getUrl` e pelo cache MD5 em `frontend/s/res`.

## Classes e IDs originais

| Classe PT-BR | ID | resCode masculino | resCode feminino | alternativo masc. | alternativo fem. |
|---|---:|---:|---:|---:|---:|
| Soldado Engenheiro | 1 | 2050070000001 | 2050080000001 | 2050070000011 | 2050080000011 |
| Músico Espiritual | 2 | 2050070000006 | 2050080000006 | 2050070000016 | 2050080000016 |
| Médico da Felicidade | 3 | 2050070000002 | 2050080000002 | 2050070000012 | 2050080000012 |
| Atirador Mágico | 4 | 2050070000005 | 2050080000005 | 2050070000015 | 2050080000015 |
| Caçador do Sol | 5 | 2050070000003 | 2050080000003 | 2050070000013 | 2050080000013 |
| Lutador Artista | 6 | 2050070000004 | 2050080000004 | 2050070000014 | 2050080000014 |

## Retratos grandes verificados

Os caminhos abaixo seguem o formato canônico `icon/creature/PC_{GENDER}_20000N.png`. Os arquivos com o hash indicado existem no cache do repositório e foram abertos para inspeção visual.

| Classe | Masculino (MD5 do caminho) | Feminino (MD5 do caminho) |
|---|---|---|
| Soldado Engenheiro | `16b660379c083d96e9bbb529f89d1e50` | `34e3e95de82dac415f4e96b4c1852b2e` |
| Músico Espiritual | `fccfff414b2c0cde7e1789e0329d947e` | `814157f477c5dc6a9e9b7e22ee15a96a` |
| Médico da Felicidade | `53ba6225a5b62807aedf5c78a059be06` | `e903f26e04ce5e88a1680f6ab17d398d` |
| Atirador Mágico | `32656098e09bc098edc97d8dacb9b8bb` | `03745c005f0f2d869b25209325a39928` |
| Caçador do Sol | `dd3ae475a1dea6c8f88f5574045632f7` | `e65b883781153e7d716912e5ee19d3f1` |
| Lutador Artista | `b8f0e41d10519df730c3122c28f68d93` | `09a1d51be84205eed2270edf549d09fa` |

## Modelos SWF verificados

Todos os 24 arquivos abaixo foram localizados no cache `frontend/s/res` por seus hashes MD5. Os caminhos lógicos são `resource/creature/PC_MALE_NNNNNN.swf` e `resource/creature/PC_FEMALE_NNNNNN.swf`.

| Classe | Masculino principal | Feminino principal | Masculino alternativo | Feminino alternativo |
|---|---|---|---|---|
| Soldado Engenheiro | `b68e68f7e6ed33ca378b507e60664d2b` | `d0f31343c4877922fc9201747607b3b3` | `05a8cd74b99040be44e03b52f6ff1adb` | `81b9d7917029ee7808907bead69d1e7a` |
| Músico Espiritual | `ff25826914665dc4620c39fb661f8224` | `ed3ae46d3adbc23ae204a920879fd8e4` | `8aa882033919e917a52df47986a83a67` | `cebf82b63135ea47dd2ab37d262c327d` |
| Médico da Felicidade | `a0008db4b557457d3063cafd295ac9df` | `25eae425871bb3907239c8de1ca1d7f4` | `f89e5f217bdea0169cc64bea0c875430` | `ea2e26e33410a2b5ff47129d3b52001d` |
| Atirador Mágico | `5fd7d0051422b1a623fbf1af9c9c7683` | `49594e35d37179abd076b8834bd1a51d` | `7ae83c8ad4f051d5abd3e2b95980866a` | `3535b390f6fa7f5ed770a107705f176f` |
| Caçador do Sol | `6fd901d68aecf577799ec3396c805f5c` | `530310cee6d8d9ddc9cbb523bb6f58e9` | `95352bd8006672b8fb4e291a4ea069a2` | `254a0a8cfc5350909fc23091f66d83e5` |
| Lutador Artista | `13641a306a668b7847d0629381ab52bc` | `4937e43ed8e4df22616d077511cc5b42` | `fcaa14b3bde8c5632bb0ebae19ee28bb` | `1172643827f112e92b9293781bb585d5` |

## Próxima etapa segura

1. Extrair os 24 SWFs e validar os conteúdos/quadros de animação.
2. Comparar os modelos com os retratos grandes e com a seleção original do cliente.
3. Confirmar se os códigos alternativos são variantes visuais utilizadas por algum fluxo específico.
4. Só então preparar alteração do cliente, mantendo os IDs originais e os sistemas atuais de equipamento, asas, assinatura e conjunto estrela.

**Estado:** inventário e disponibilidade confirmados; extração/inspeção dos SWFs e integração visual ainda pendentes.