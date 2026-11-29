# Auditoria de equipamentos — slots, DTOs e aparência

**Data:** 2026-11-29  
**Base:** `main` após a correção do mascote ativo (`a6b2a990`)  
**Escopo:** contrato de equipamento entre domínio Go, payload de login, callbacks de equipar/desequipar e cliente Flash.

## 1. Estado do CI após a correção anterior

A execução da branch `main` para a PR #26 terminou com sucesso (`46258605012`). A correção do campo `activePetObject` está integrada e validada pelo CI.

## 2. Slots e IDs globais

O domínio Go define 11 posições principais de equipamento, índices 0–10:
- 0 arma;
- 1 mão secundária;
- 2 capacete;
- 3 peitoral;
- 4 luvas;
- 5 botas;
- 6 colar;
- 7 e 8 anéis;
- 9 cinto;
- 10 capa.

Para itens equipados, `CalculateSID()` calcula `sid = 1 + slotIndex`. Portanto, esses 11 slots correspondem aos SIDs 1–11. O domínio também distingue slots de equipamento de mascote (`SlotTypePetEquipped`, SID 1001–1200), bolsas, banco, bolsa temporária e bolsa de missão.

## 3. DTO do item para o Flash

`Item.ToDTO()` emite, entre outros:
- identidade: `id`, `itemId`, `giid`, `tid`, `cid`;
- localização: `sid`, `slotType`, `slotIndex`;
- tipo/quantidade: `type`, `itemType`, `stackNum`, `stackCount`;
- progressão/aparência: `upgradeNum`, `starLv`, `color`, `colorCode`, `preNameType`;
- durabilidade opcional e propriedades específicas persistidas.

Para equipamento, `type` usa o identificador de tabela Flash 18. Propriedades persistidas são copiadas para o DTO, preservando campos específicos como qualidade, atributos, elemento e dados de fabricação. A cor de exibição é normalizada separadamente do `ColorCode` persistido.

## 4. Lista de efeitos de conjunto

O payload de login inclui `equipActiveList`, construído a partir do equipamento atualmente equipado. O builder inicializa as chaves de SID 1–22 como booleanos e ativa o SID correspondente apenas quando:
- o template declara `ActiveEquipID`;
- o equipamento parceiro está equipado;
- o valor de `ActivePropNum` é positivo;
- os elementos dos dois equipamentos coincidem.

O handler de equipar/desequipar envia `onEquipActiveList` após a operação. Há teste de handler cobrindo parceiro ausente e elemento incompatível, além de conjunto ativo válido.

## 5. Aparência e atributos

A agregação de atributos do equipamento é feita por `AggregateEquipmentStats`, que combina atributos base, gemas, bônus de conjunto e efeitos adicionais. O payload de login aplica esses bônus ao construir `cProp`.

Após equipar/desequipar, o handler sincroniza HP/MP e envia `onEquipActiveList`; callbacks específicos de aparência usam `onEquipOn` e `onEquipOff` para arma, flyer, roupa e asa. O payload inicial também inclui aparência resolvida e `dressInfo` normalizado.

## 6. Pontos que ainda exigem validação

1. Confirmar por leitura dos consumidores ActionScript o significado de cada SID 1–22 e a correspondência dos slots adicionais, sem assumir que os 11 slots do domínio cobrem todas as posições visuais.
2. Comparar a estrutura de `BuildClientItemDTO` com todos os campos lidos pelas telas de inventário/equipamento, inclusive qualidade decimal, prefixos, durabilidade, elemento e propriedades especiais.
3. Verificar se `onEquipOn`/`onEquipOff` carregam exatamente os campos e tipos esperados para cada posição.
4. Testar persistência de equipar/desequipar, item deslocado, bônus, gemas e aparência após reconexão.
5. Validar SIDs de equipamentos de mascotes (1001–1200) separadamente dos slots do personagem.
6. Realizar sessão de teste real no Ruffle/browser; CI não comprova renderização visual.

## Conclusão

A arquitetura possui caminhos distintos e identificáveis para slots, DTOs, bônus, lista de conjuntos e callbacks visuais. Existem testes automatizados de conjunto e handlers de equipar/desequipar. Não foi comprovado nesta etapa um defeito específico de slot ou aparência; por segurança, nenhuma mudança funcional foi feita. A próxima tarefa deve ser a comparação campo a campo dos DTOs com os consumidores ActionScript e testes de persistência de ponta a ponta.
