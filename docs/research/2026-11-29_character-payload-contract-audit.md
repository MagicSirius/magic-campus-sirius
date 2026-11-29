# Auditoria do payload de personagem — contrato ActionScript × Go

**Data:** 2026-11-29  
**Base:** `main` após o merge da PR #23  
**Escopo:** comparar o payload enviado por `onChooseCharactor` e `onCreateCharactor` com o modelo ActionScript do cliente e os builders do backend.

## Resultado

O backend constrói um payload extenso em `internal/presentation/rtmp/handlers/auth/login_payload.go`. A estrutura inclui identidade, classe, gênero, nível, experiência, mapa/posição, moedas, HP/MP/SP, atributos, recursos, mascotes, aparência, inventário, equipamentos, habilidades, guilda, conquistas, missões, dados offline e configurações de interface.

O cliente usa `Charactor.data` e `Player.data` para aplicar o objeto recebido; `Player` expõe campos como `attStrength`, `attAgility`, `attStamina`, `attIntelligence`, `attEnergy`, `petList`, `skillList` e `equipActiveList`. Isso sustenta a necessidade de validar nomes e tipos do payload, não apenas a presença do callback.

## 1. Campos centrais identificados no servidor

| Grupo | Campos enviados | Observação |
|---|---|---|
| Identidade | `id`, `name`, `classId`, `gender` | Campos base para criar o objeto do personagem |
| Progressão | `level`, `exp`, `expSkill`, `expRe`, `cl` | Experiência acumulada, habilidade, renascimento e classe |
| Localização | `posMapId`, `posX`, `posY`, `posCenterX`, `posCenterY`, `dir`, `posDir` | Estado inicial de mapa e posição |
| Recursos vitais | `currentHp`, `currentMp`, `currentSp`, `hpMax`, `mpMax`, `spMax` | Valores atuais e máximos |
| Atributos | `attStrength`, `attAgility`, `attStamina`, `attIntelligence`, `attEnergy`, `attLastPoint` | Atributos são serializados como strings em parte do payload |
| Moedas | `money`, `moneyBind`, `gold`, `goldBind` | Valores monetários do personagem |
| Mascotes | `showPetId`, `petList`, `petMaxNum`, `petguardout`, `petguardin` | Inclui lista de mascotes e estado selecionado/guardião |
| Equipamento/aparência | `equipActiveList`, `dressInfo`, `star`, `resCode`, `imgCode`, `iconCode`, `portraitCode`, `colorCode` | Equipamento ativo e aparência calculada |
| Conteúdo de jogo | `s`, `i`, `cData`, `cProp`, `guild`, `gData`, `gi`, `achieveLog`, `quest`/contadores | Habilidades, itens, propriedades e dados relacionados |
| Sessão/estado | `offlineTime`, `serverTime`, `interfaceData`, `guideOpen`, `guideFlag` | Dados de sessão e interface |

A lista é representativa, não uma enumeração completa de todas as chaves. O builder também agrega blobs e dados opcionais de sistemas especializados.

## 2. Evidência de testes existentes

`internal/presentation/rtmp/handlers/auth/handler_test.go` já contém testes do payload que verificam, entre outros pontos:
- presença e conteúdo de `cData` e propriedades calculadas;
- `equiptList` com slots esperados (incluindo arma e flyer);
- tratamento de aparência quando a roupa está oculta ou transformada;
- preservação de propriedades de elementos de equipamento;
- dados de pets, habilidades, atributos e outras estruturas do personagem.

Isso é uma boa base de regressão, mas não substitui uma comparação completa contra todos os campos realmente lidos pelo cliente.

## 3. Riscos e validações pendentes

1. **Tipos numéricos:** o cliente ActionScript converte alguns campos para `int`/`Number`; o backend envia mistura de inteiros, `int64`, strings numéricas e mapas. Verificar campo por campo, principalmente atributos e experiência.
2. **Nomes de propriedades:** comparar `attEnergy`/`Spirit`, `exp`/`expSkill` e nomes históricos do cliente; evitar renomear sem evidência de uso.
3. **Mascotes:** verificar formato das chaves de `petList`, conteúdo de cada registro e correspondência de `showPetId`.
4. **Equipamentos:** validar `equipActiveList`, `cData.equiptList`, slots e dados de aparência com itens efetivamente equipados.
5. **Campos opcionais:** determinar se ausente, `null`, `0`, string vazia e mapa vazio têm semânticas distintas no ActionScript.
6. **AMF/Ruffle:** validar a representação serializada de mapas, arrays e inteiros em uma sessão real do navegador.

## 4. Conclusão

- **Confirmado no código:** o builder do servidor inclui os principais grupos de dados necessários ao objeto `Player` do cliente.
- **Confirmado por testes existentes:** há cobertura para partes de `cData`, slots de equipamento, aparência e elementos.
- **Ainda não comprovado:** compatibilidade de todos os campos/tipos com o cliente em runtime, incluindo mascotes, habilidades e dados de inventário.

## 5. Próximo lote

- Extrair as propriedades efetivamente lidas por `Player.data`, `Charactor.data` e `Creature.data`.
- Comparar o conjunto de propriedades lidas com as chaves produzidas pelo builder Go.
- Classificar cada propriedade como obrigatória, opcional, alias histórico ou não usada.
- Criar testes table-driven para campos críticos e casos `nil`/zero/string numérica.
- Executar os testes e validar uma sessão de jogo pelo Ruffle/browser antes de alterar payloads.

Nenhuma alteração funcional foi feita no cliente, backend ou Railway nesta auditoria.
