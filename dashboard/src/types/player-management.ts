export type PlayerActionRequest = {
    action: string
    targetId: number
    payload?: Record<string, unknown>
}

export type PlayerActionResponse = {
    ok: boolean
    action: string
    targetId: number
    deliveryMode?: string
    statusMessage?: string
    data?: unknown
}

export type PlayerDetailData = {
    character: Record<string, unknown>
    online: boolean
    session?: {
        mapId: number
        channelId: number
        positionX: number
        positionY: number
        connectedAt?: string
    }
}

export const CURRENCY_GROUPS = [
    "Principais",
    "Batalha",
    "Eventos",
    "Guilda",
    "Especiais",
    "Cristais mágicos",
    "Loja de NPC",
    "Treinamento da alma",
    "Decoração",
    "Entre servidores",
    "Diários e diversos",
    "Progressão",
    "Alma do mascote",
    "Espírito de guerra",
    "Coração de monstro",
    "Obsidiana",
    "Pedras de mascote",
    "Formação mágica e estrelas",
    "Talentos de mascote",
    "Selo de pedra",
] as const

export type CurrencyGroup = (typeof CURRENCY_GROUPS)[number]

export type CurrencyOption = {
    key: string
    label: string
    group: CurrencyGroup
    dtoKey: string
    editable?: boolean
    description?: string
}

export const CURRENCY_OPTIONS: CurrencyOption[] = [
    { key: "money", label: "Pratas", group: "Principais", dtoKey: "money" },
    { key: "moneyBind", label: "Papel de pratas", group: "Principais", dtoKey: "moneyBind" },
    { key: "gold", label: "Ouro", group: "Principais", dtoKey: "gold" },
    { key: "goldBind", label: "Papel de ouro", group: "Principais", dtoKey: "goldBind" },
    { key: "honor", label: "Honra", group: "Principais", dtoKey: "honor" },

    { key: "btPnt", label: "Pontos de arena", group: "Batalha", dtoKey: "arenaPoints" },
    { key: "expBattle", label: "Méritos de Batalha / Pontos PK", group: "Batalha", dtoKey: "expBattle" },
    { key: "dogM", label: "Medalha do Cão", group: "Batalha", dtoKey: "dogMedal" },
    { key: "cbM", label: "Medalha de Aquiles", group: "Batalha", dtoKey: "achillesMedal" },
    { key: "act", label: "Medalha da Aliança", group: "Batalha", dtoKey: "groupPvpMedal" },
    { key: "paPnt", label: "Pontos de arena de mascotes", group: "Batalha", dtoKey: "petArenaPoint" },
    { key: "petPK_202504", label: "Pontos de atividade da Arena de Mascotes", group: "Batalha", dtoKey: "petArenaActPoint" },

    { key: "yuandan", label: "Pontos de Ano Novo", group: "Eventos", dtoKey: "newYearPoint", description: "Server may suffix the year (yuandan24) — all map to this key" },
    { key: "lyP14", label: "Pontos do Ano Novo Lunar", group: "Eventos", dtoKey: "lunaPoint", description: "Also matches lyP_* family" },
    { key: "vtP14", label: "Pontos do Dia dos Namorados", group: "Eventos", dtoKey: "valentinePoint", description: "Also matches vtP_* family" },
    { key: "ltP14", label: "Pontos do Festival das Lanternas", group: "Eventos", dtoKey: "lanternPoint", description: "Also matches ltP_* family" },
    { key: "lbP14", label: "Pontos do Dia do Trabalho", group: "Eventos", dtoKey: "laborPoint", description: "Also matches lbP_* family" },
    { key: "fishPnt", label: "Pontos de pesca", group: "Eventos", dtoKey: "fishingPoint" },
    { key: "xP23", label: "Pontos do festival Qixi", group: "Eventos", dtoKey: "qixiPoint" },
    { key: "smP14", label: "Pontos de verão", group: "Eventos", dtoKey: "summerPoint", description: "Também corresponde à família smP_*" },
    { key: "thBirthPnt5", label: "Pontos de aniversário", group: "Eventos", dtoKey: "annualThird" },
    { key: "christmas", label: "Pontos de Natal", group: "Eventos", dtoKey: "xmasPoint", description: "christmas* year-suffixed variants all map here" },
    { key: "nationalDayPnt", label: "Pontos do Dia Nacional", group: "Eventos", dtoKey: "nationalDayPoint" },
    { key: "wcPnt18", label: "Pontos da Copa do Mundo", group: "Eventos", dtoKey: "worldCupPoint" },
    { key: "wcPnt18gold", label: "Ouro da Copa do Mundo", group: "Eventos", dtoKey: "goldWorldCup" },
    { key: "a5Pnt", label: "Pontos olímpicos", group: "Eventos", dtoKey: "summerGamePoint" },
    { key: "anni2017", label: "Pontos de aniversário do servidor", group: "Eventos", dtoKey: "anniversaryPoint", description: "Apesar do sufixo de ano, este é o registro permanente de aniversário" },
    { key: "d11Pnt2020", label: "Pontos do Dia dos Solteiros", group: "Eventos", dtoKey: "double11Point" },
    { key: "explorerPnt", label: "Pontos ShowTime", group: "Eventos", dtoKey: "showTimePoint" },
    { key: "st2312Pnt", label: "Pontos de consumo do aniversário", group: "Eventos", dtoKey: "anniConsumePoint" },
    { key: "txkc2508p", label: "Pontos ShowTime 2", group: "Eventos", dtoKey: "showTime2Point" },

    { key: "guildContrib", label: "Contribuição de guilda", group: "Guilda", dtoKey: "guildContrib" },
    { key: "donateContrib", label: "Contribuição por doações", group: "Guilda", dtoKey: "donateContrib" },

    { key: "petChip", label: "Fragmento de montaria", group: "Especiais", dtoKey: "petChip" },
    { key: "petguardout", label: "Guarda de mascote (saída)", group: "Especiais", dtoKey: "petguardout" },
    { key: "petguardin", label: "Guarda de mascote (entrada)", group: "Especiais", dtoKey: "petguardin" },
    { key: "shishangdian", label: "Bônus do Shop", group: "Especiais", dtoKey: "shishangdian", description: "Espelha Character.ShopGold" },
    { key: "mcbeans", label: "MC Beans", group: "Especiais", dtoKey: "mcbeans" },

    { key: "magiccystalrec", label: "Pó mágico", group: "Cristais mágicos", dtoKey: "magiccystalrec" },
    { key: "magiccystalpre", label: "Cristal eterno", group: "Cristais mágicos", dtoKey: "magiccystalpre" },
    { key: "magiccystallimit", label: "Cristal supremo", group: "Cristais mágicos", dtoKey: "magiccystallimit" },

    { key: "wisdonCrystal", label: "Cristal da sabedoria", group: "Loja de NPC", dtoKey: "wisdonCrystal", description: "O cliente contém o erro de digitação 'wisdon' — o moneyType é espelhado exatamente" },
    { key: "couragePoint", label: "Pontos de coragem", group: "Loja de NPC", dtoKey: "couragePoint" },
    { key: "heroScore2507", label: "Pontos de herói", group: "Loja de NPC", dtoKey: "heroScore2507" },
    { key: "xmCandy24", label: "Doces de Natal", group: "Loja de NPC", dtoKey: "xmCandy24" },
    { key: "xcds2403p", label: "Pontos de recompensa de evento", group: "Loja de NPC", dtoKey: "xcds2403p" },

    { key: "mysteryCrystal", label: "Cristal misterioso", group: "Treinamento da alma", dtoKey: "mysteryCrystal" },

    { key: "decoSilver", label: "Prata arcana", group: "Decoração", dtoKey: "decoSilver" },
    { key: "runeExp", label: "Experiência de runa", group: "Decoração", dtoKey: "runeExp" },

    { key: "yijieElement", label: "Elemento de alta energia", group: "Entre servidores", dtoKey: "yijieElement" },

    { key: "rebatepoint", label: "Essência de poder mágico", group: "Diários e diversos", dtoKey: "rebatepoint" },
    { key: "exPoint", label: "Pontos de troca de recompensas", group: "Diários e diversos", dtoKey: "exPoint" },
    { key: "point", label: "Pontos", group: "Diários e diversos", dtoKey: "point" },
    { key: "threePvpPnt", label: "Medalha do herói", group: "Diários e diversos", dtoKey: "threePvpPnt" },

    { key: "soulPnt", label: "Pontos de alma", group: "Progressão", dtoKey: "soulPnt", description: "Persistido por Character.SoulPoints — também pode ser editado na aba Progressão" },
    { key: "movePnt", label: "Pontos de ação", group: "Progressão", dtoKey: "movePnt", editable: false, description: "A reinicialização diária é controlada pelo sistema de Propriedade Mágica — edite pelo painel correspondente" },

    { key: "realSoulStone", label: "Pedra da alma verdadeira", group: "Alma do mascote", dtoKey: "realSoulStone" },
    { key: "realSoulCrystal", label: "Cristal da alma divina", group: "Alma do mascote", dtoKey: "realSoulCrystal" },
    { key: "realSoulWater", label: "Orvalho de coleta", group: "Alma do mascote", dtoKey: "realSoulWater" },

    { key: "warSprite", label: "Pedra da coragem", group: "Espírito de guerra", dtoKey: "warSprite", description: "Diferente do JSONB de atributos warSprite (mapas de modelos)" },
    { key: "battleSprite", label: "Pedra da determinação", group: "Espírito de guerra", dtoKey: "battleSprite" },

    { key: "monsterHeart", label: "Energia demoníaca", group: "Coração de monstro", dtoKey: "monsterHeart", description: "Diferente do JSONB de atributos monsterHeart" },
    { key: "mhjingshi", label: "Cristal do coração", group: "Coração de monstro", dtoKey: "mhjingshi" },

    { key: "heiyaoshiPoint", label: "Pedra de obsidiana", group: "Obsidiana", dtoKey: "heiyaoshiPoint", description: "Diferente do JSONB de atributos heiyaoshi" },
    { key: "heiyaoshiPoint2", label: "Essência de obsidiana", group: "Obsidiana", dtoKey: "heiyaoshiPoint2" },

    { key: "energyStone", label: "Pedra de concentração espiritual", group: "Pedras de mascote", dtoKey: "energyStone", description: "Vinculado ao personagem, apesar do nome do painel" },

    { key: "npPnt", label: "Energia natural", group: "Formação mágica e estrelas", dtoKey: "npPnt" },
    { key: "elementPnt", label: "Elemento", group: "Formação mágica e estrelas", dtoKey: "elementPnt" },
    { key: "starPnt", label: "Pontos da constelação", group: "Formação mágica e estrelas", dtoKey: "starPnt" },

    { key: "pvePoint", label: "Pontos de PvE de mascote", group: "Talentos de mascote", dtoKey: "pvePoint" },

    { key: "stoneSealPoint", label: "Pontos do selo de pedra", group: "Selo de pedra", dtoKey: "stoneSealPoint" },
]

export type PlayerActionType =
    | "kick"
    | "transport"
    | "set_currency"
    | "set_attributes"
    | "advance_progression"
    | "set_progression"
    | "set_combat_stats"
    | "set_resources"
    | "set_dress_panel"
    | "set_life_skills"
    | "set_gm_level"
    | "remove_item"
    | "update_item"
    | "get_inventory"
    | "get_pets"
    | "update_pet"
    | "delete_pet"
    | "player_detail"
    | "get_feature_states"
    | "set_feature_state"
    | "get_relationships"
    | "set_relationship"
    | "delete_relationship"

export type Relationship = {
    id: number
    otherId: number
    otherName: string
    type: number
    groupId: number
    nickname: string
    intimacy: number
    createdAt: string
}

export const RELATIONSHIP_TYPES: { value: number; label: string }[] = [
    { value: 0, label: "Amigos" },
    { value: 1, label: "Lista de bloqueio" },
    { value: 2, label: "Inimigos" },
    { value: 3, label: "Casal" },
    { value: 4, label: "Mestre e aprendiz" },
    { value: 5, label: "Irmandade" },
]

export type FeatureState = {
    featureKey: string
    state: Record<string, unknown>
}

export type FeatureScalarField = {
    path: string
    label: string
    min?: number
    max?: number
}

export type FeatureSystem = {
    featureKey: string
    label: string
    scalarFields?: FeatureScalarField[]
}

export const FEATURE_SYSTEMS: FeatureSystem[] = [
    {
        featureKey: "monster_heart",
        label: "Energia demoníaca",
    },
    {
        featureKey: "rune",
        label: "Runa",
        scalarFields: [{ path: "upLvlHole", label: "Nível de aprimoramento do encaixe" }],
    },
    {
        featureKey: "rune_chip",
        label: "Fragmento de runa",
    },
    {
        featureKey: "magic_array",
        label: "Formação mágica",
        scalarFields: [
            { path: "pickCount", label: "Quantidade de escolhas", min: 0, max: 12 },
            { path: "refreshCount", label: "Quantidade de renovações", min: 0, max: 10 },
            { path: "buyPickCount", label: "Escolhas compradas", min: 0 },
        ],
    },
    {
        featureKey: "mystery_treasure",
        label: "Tesouro misterioso",
        scalarFields: [
            { path: "skiLvl", label: "Nível da habilidade", min: 0 },
            { path: "skiPt", label: "Pontos de habilidade", min: 0 },
        ],
    },
    {
        featureKey: "deco_hole",
        label: "Encaixe de decoração",
    },
    {
        featureKey: "explorer_medal",
        label: "Medalha de exploração",
        scalarFields: [
            { path: "level", label: "Nível", min: 0, max: 100 },
            { path: "score", label: "Pontuação", min: 0 },
        ],
    },
    {
        featureKey: "pet_pve",
        label: "Pet PVE",
        scalarFields: [
            { path: "ppvefloor", label: "Andar do PvE", min: 0, max: 150 },
            { path: "freeTime", label: "Tentativas gratuitas", min: 0, max: 3 },
        ],
    },
]

export type InventoryItem = {
    id: number
    templateId: number
    templateName: string
    templateTableId: number
    itemType: number
    slotType: number
    slotIndex: number
    sid: number
    stackCount: number
    isBound: boolean
    colorCode: number
    enchantLevel: number
    starLevel: number
    durability?: number | null
    maxDurability?: number | null
    iconCode: number
    resCode: number
    preNameType: number
    properties?: Record<string, unknown>
}

export type InventoryData = {
    bagSlots: number
    bankSlots: number
    tempBagSlots: number
    questBagSlots: number
    petItemBagSlots: number
    petSlots: number
    equipSlots: number
    items: InventoryItem[]
}

export type PetData = {
    id: number
    tid: number
    petName: string
    level: number
    exp: number
    upgradeNum: number
    element: number
    evolutionLv: number
    growRate: number
    currentHp: number
    currentMp: number
    hpMax: number
    mpMax: number
    aptStrength: number
    aptAgility: number
    aptStamina: number
    aptIntelligence: number
    aptEnergy: number
    aptStrengthEx: number
    aptAgilityEx: number
    aptStaminaEx: number
    aptIntelligenceEx: number
    aptEnergyEx: number
    binded?: string | number
    state?: number
    featherLevel?: number
    attack?: number
    defense?: number
    magicAttack?: number
    magicDefense?: number
    speed?: number
    creatureData?: Record<string, unknown>
    [key: string]: unknown
}

export type PetsData = {
    petSlots: number
    pets: PetData[]
}

export const SLOT_TYPE_EQUIPPED = 1
export const SLOT_TYPE_BAG = 0
export const SLOT_TYPE_BANK = 2
export const SLOT_TYPE_TEMPBAG = 3
export const SLOT_TYPE_QUESTBAG = 4
export const SLOT_TYPE_PETITEMBAG = 5
export const SLOT_TYPE_PETEQUIPPED = 6

export const SLOTS_PER_BAG_PAGE = 30

export const COLOR_PREFIX: Record<
    number,
    { prefix: string; hex: string; label: string }
> = {
    0: { prefix: "", hex: "#FFFFFF", label: "Padrão" },
    1: { prefix: "Normal", hex: "#FFFFFF", label: "Branco" },
    2: { prefix: "Aprimorado", hex: "#22C55E", label: "Verde" },
    3: { prefix: "Refinado", hex: "#3B82F6", label: "Azul" },
    4: { prefix: "Perfeito", hex: "#D946EF", label: "Roxo" },
    5: { prefix: "Excelente", hex: "#F59E0B", label: "Laranja" },
}

export const EQUIP_SLOT_LABELS: Array<{ index: number; label: string }> = [
    { index: 0, label: "Capacete" },
    { index: 1, label: "Cinto" },
    { index: 2, label: "Arma" },
    { index: 3, label: "Armadura" },
    { index: 4, label: "Calça" },
    { index: 5, label: "Acessório 1" },
    { index: 6, label: "Acessório auxiliar" },
    { index: 7, label: "Colar" },
    { index: 8, label: "Anel" },
    { index: 9, label: "Ombreira" },
    { index: 10, label: "Acessório 2" },
    { index: 11, label: "Bota" },
    { index: 12, label: "Luvas de coleta" },
    { index: 13, label: "Voo" },
    { index: 14, label: "Arma divina principal" },
    { index: 15, label: "Arma divina secundária 1" },
    { index: 16, label: "Arma divina secundária 2" },
    { index: 17, label: "Arma divina secundária 3" },
    { index: 18, label: "Arma divina secundária 4" },
    { index: 19, label: "Arma divina secundária 5" },
    { index: 20, label: "Traje" },
    { index: 21, label: "Asas" },
]
