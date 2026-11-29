# Extração seletiva do SWF para investigar os rankings

Este procedimento usa GitHub Actions e FFDec em um runner temporário. Não exige instalação local, não altera o SWF e não adiciona o binário ao Git.

## Preparação única

1. Hospede o SWF original em um endereço HTTPS de download direto acessível pelo runner do GitHub Actions. Pode ser armazenamento privado com URL temporária, desde que o link continue válido durante a execução.
2. No repositório `MagicSirius/magic-campus-sirius`, abra **Settings → Secrets and variables → Actions → New repository secret**.
3. Crie o segredo `MAGIC_CAMPUS_SWF_URL` e coloque nele o endereço HTTPS. Não coloque o link em arquivos, issues ou mensagens públicas.
4. Abra **Actions → Extract SWF ranking contracts → Run workflow**.

## Resultado

O workflow baixa o arquivo para armazenamento temporário, valida a assinatura SWF, executa FFDec 26.6.0 para exportar ActionScript e filtra somente trechos que mencionam chamadas, painéis e campos relacionados a Nove Chefes e Guerra de Guildas.

O artefato `swf-ranking-contract-excerpts` contém somente `report.md` com nomes dos arquivos e trechos de código. O SWF, o ZIP do FFDec e a exportação completa são removidos antes do upload do artefato. O artefato expira em 7 dias.

## Limites e segurança

- O link precisa ser HTTPS e permitir download direto; o workflow limita o arquivo a 500 MiB.
- O endereço fica em um GitHub Actions Secret, não em parâmetro de workflow nem no log.
- O runner é temporário; o arquivo original não é versionado nem publicado como artefato.
- A extração é somente leitura. Não há comando de importação, patch ou regravação do SWF.
- O FFDec pode não reconstruir perfeitamente código ofuscado. Ausência de correspondências não prova ausência do recurso.
- O workflow ainda precisa ser integrado à branch principal antes de poder ser executado pelo botão manual do GitHub Actions.

## Referências técnicas

- FFDec CLI: https://github.com/jindrapetrik/jpexs-decompiler/wiki/Commandline-arguments
- Release FFDec 26.6.0: https://github.com/jindrapetrik/jpexs-decompiler/releases/tag/version26.6.0

Não use um endereço de arquivo que exija login interativo. Para armazenamento privado, use um link temporário de download direto e com prazo suficiente para a execução.