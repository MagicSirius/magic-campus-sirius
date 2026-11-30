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
    { key: "dogM", label: "Huy Chương Cẩu", group: "Batalha", dtoKey: "dogMedal" },
    { key: "cbM", label: "Huy Chương Achilles", group: "Batalha", dtoKey: "achillesMedal" },
    { key: "act", label: "Huy Chương Liên Minh", group: "Batalha", dtoKey: "groupPvpMedal" },
    { key: "paPnt", label: "Pontos de arena de mascotes", group: "Batalha", dtoKey: "petArenaPoint" },
    { key: "petPK_202504", label: "Điểm HĐ Đấu Trường Pet", group: "Batalha", dtoKey: "petArenaActPoint" },

    { key: "yuandan", label: "Pontos de Ano Novo", group: "Eventos", dtoKey: "newYearPoint", description: "Server may suffix the year (yuandan24) — all map to this key" },
    { key: "lyP14", label: "Pontos do Ano Novo Lunar", group: "Eventos", dtoKey: "lunaPoint", description: "Also matches lyP_* family" },
    { key: "vtP14", label: "Pontos do Dia dos Namorados", group: "Eventos", dtoKey: "valentinePoint", description: "Also matches vtP_* family" },
    { key: "ltP14", label: "Pontos do Festival das Lanternas", group: "Eventos", dtoKey: "lanternPoint", description: "Also matches ltP_* family" },
    { key: "lbP14", label: "Pontos do Dia do Trabalho", group: "Eventos", dtoKey: "laborPoint", description: "Also matches lbP_* family" },
    { key: "fishPnt", label: "Pontos de pesca", group: "Eventos", dtoKey: "fishingPoint" },
    { key: "xP23", label: "Pontos do festival Qixi", group: "Eventos", dtoKey: "qixiPoint" },
    { key: "smP14", label: "Pontos de verão", group: "Eventos", dtoKey: "summerPoint", description: "Also matches smP_* family" },
    { key: "thBirthPnt5", label: "Pontos de aniversário", group: "Eventos", dtoKey: "annualThird" },
    { key: "christmas", label: "Pontos de Natal", group: "Eventos", dtoKey: "xmasPoint", description: "christmas* year-suffixed variants all map here" },
    { key: "nationalDayPnt", label: "Pontos do Dia Nacional", group: "Eventos", dtoKey: "nationalDayPoint" },
    { key: "wcPnt18", label: "Pontos da Copa do Mundo", group: "Eventos", dtoKey: "worldCupPoint" },
    { key: "wcPnt18gold", label: "Ouro da Copa do Mundo", group: "Eventos", dtoKey: "goldWorldCup" },
    { key: "a5Pnt", label: "Pontos olímpicos", group: "Eventos", dtoKey: "summerGamePoint" },
    { key: "anni2017", label: "Pontos de aniversário do servidor", group: "Eventos", dtoKey: "anniversaryPoint", description: "Despite the year suffix this is the permanent anniversary register" },
    { key: "d11Pnt2020", label: "Pontos do Dia dos Solteiros", group: "Eventos", dtoKey: "double11Point" },
    { key: "explorerPnt", label: "Pontos ShowTime", group: "Eventos", dtoKey: "showTimePoint" },
    { key: "st2312Pnt", label: "Điểm Tiêu Hao Chu Niên", group: "Eventos", dtoKey: "anniConsumePoint" },
    { key: "txkc2508p", label: "Pontos ShowTime 2", group: "Eventos", dtoKey: "showTime2Point" },

    { key: "guildContrib", label: "Contribuição de guilda", group: "Guilda", dtoKey: "guildContrib" },
    { key: "donateContrib", label: "Contribuição por doações", group: "Guilda", dtoKey: "donateContrib" },

    { key: "petChip", label: "Mảnh Thú Cưỡi", group: "Especiais", dtoKey: "petChip" },
    { key: "petguardout", label: "Vệ Sĩ Pet (Ra)", group: "Especiais", dtoKey: "petguardout" },
    { key: "petguardin", label: "Vệ Sĩ Pet (Vào)", group: "Especiais", dtoKey: "petguardin" },
    { key: "shishangdian", label: "Bônus do Shop", group: "Especiais", dtoKey: "shishangdian", description: "Mirrors Character.ShopGold" },
    { key: "mcbeans", label: "MC Beans", group: "Especiais", dtoKey: "mcbeans" },

    { key: "magiccystalrec", label: "Bụi Ma Thuật", group: "Cristais mágicos", dtoKey: "magiccystalrec" },
    { key: "magiccystalpre", label: "Pha Lê Vĩnh Hằng", group: "Cristais mágicos", dtoKey: "magiccystalpre" },
    { key: "magiccystallimit", label: "Pha Lê Cực Hạn", group: "Cristais mágicos", dtoKey: "magiccystallimit" },

    { key: "wisdonCrystal", label: "Kết Tinh Trí Thạch", group: "Loja de NPC", dtoKey: "wisdonCrystal", description: "Client typo 'wisdon' — moneyType is mirrored exactly" },
    { key: "couragePoint", label: "Pontos de coragem", group: "Loja de NPC", dtoKey: "couragePoint" },
    { key: "heroScore2507", label: "Pontos de herói", group: "Loja de NPC", dtoKey: "heroScore2507" },
    { key: "xmCandy24", label: "Doces de Natal", group: "Loja de NPC", dtoKey: "xmCandy24" },
    { key: "xcds2403p", label: "Pontos de recompensa de evento", group: "Loja de NPC", dtoKey: "xcds2403p" },

    { key: "mysteryCrystal", label: "Kết Tinh Thần Bí", group: "Treinamento da alma", dtoKey: "mysteryCrystal" },

    { key: "decoSilver", label: "Bí Ngân", group: "Decoração", dtoKey: "decoSilver" },
    { key: "runeExp", label: "Exp Phù Văn", group: "Decoração", dtoKey: "runeExp" },

    { key: "yijieElement", label: "Nguyên Tố Cao Năng", group: "Entre servidores", dtoKey: "yijieElement" },

    { key: "rebatepoint", label: "Ma Lực Chi Tinh", group: "Diários e diversos", dtoKey: "rebatepoint" },
    { key: "exPoint", label: "Đổi Điểm Thưởng", group: "Diários e diversos", dtoKey: "exPoint" },
    { key: "point", label: "Pontos", group: "Diários e diversos", dtoKey: "point" },
    { key: "threePvpPnt", label: "Huy Chương Dũng Sĩ", group: "Diários e diversos", dtoKey: "threePvpPnt" },

    { key: "soulPnt", label: "Pontos de alma", group: "Progressão", dtoKey: "soulPnt", description: "Persisted via Character.SoulPoints — also editable from the Progression tab" },
    { key: "movePnt", label: "Pontos de ação", group: "Progressão", dtoKey: "movePnt", editable: false, description: "Daily-reset semantics owned by the Magic Estate subsystem — edit via the Magic Estate panel" },

    { key: "realSoulStone", label: "Chân Hồn Thạch", group: "Alma do mascote", dtoKey: "realSoulStone" },
    { key: "realSoulCrystal", label: "Kết Tinh Thần Dụ", group: "Alma do mascote", dtoKey: "realSoulCrystal" },
    { key: "realSoulWater", label: "Lộ Thu Thập", group: "Alma do mascote", dtoKey: "realSoulWater" },

    { key: "warSprite", label: "Dũng Khí Thạch", group: "Espírito de guerra", dtoKey: "warSprite", description: "Distinct from the warSprite stat-feature JSONB (template maps)" },
    { key: "battleSprite", label: "Ý Chí Thạch", group: "Espírito de guerra", dtoKey: "battleSprite" },

    { key: "monsterHeart", label: "Ma Năng", group: "Coração de monstro", dtoKey: "monsterHeart", description: "Distinct from the monsterHeart stat-feature JSONB" },
    { key: "mhjingshi", label: "Tâm Tinh Thạch", group: "Coração de monstro", dtoKey: "mhjingshi" },

    { key: "heiyaoshiPoint", label: "Hắc Diệu Thạch", group: "Obsidiana", dtoKey: "heiyaoshiPoint", description: "Distinct from the heiyaoshi stat-feature JSONB" },
    { key: "heiyaoshiPoint2", label: "Tinh Hoa Hắc Diệu Thạch", group: "Obsidiana", dtoKey: "heiyaoshiPoint2" },

    { key: "energyStone", label: "Tụ Linh Thạch", group: "Pedras de mascote", dtoKey: "energyStone", description: "Character-scoped despite the panel name" },

    { key: "npPnt", label: "Năng Lượng Tự Nhiên", group: "Formação mágica e estrelas", dtoKey: "npPnt" },
    { key: "elementPnt", label: "Nguyên Tố", group: "Formação mágica e estrelas", dtoKey: "elementPnt" },
    { key: "starPnt", label: "Điểm Tinh Cung (Star Points)", group: "Formação mágica e estrelas", dtoKey: "starPnt" },

    { key: "pvePoint", label: "Điểm PVE Pet", group: "Talentos de mascote", dtoKey: "pvePoint" },

    { key: "stoneSealPoint", label: "Điểm Ấn Thạch", group: "Selo de pedra", dtoKey: "stoneSealPoint" },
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
        label: "Ma Năng (Monster Heart)",
    },
    {
        featureKey: "rune",
        label: "Phù Văn (Rune)",
        scalarFields: [{ path: "upLvlHole", label: "Up Level Hole" }],
    },
    {
        featureKey: "rune_chip",
        label: "Mảnh Phù Văn (Rune Chip)",
    },
    {
        featureKey: "magic_array",
        label: "Trận Pháp (Magic Array)",
        scalarFields: [
            { path: "pickCount", label: "Pick Count", min: 0, max: 12 },
            { path: "refreshCount", label: "Refresh Count", min: 0, max: 10 },
            { path: "buyPickCount", label: "Buy Pick Count", min: 0 },
        ],
    },
    {
        featureKey: "mystery_treasure",
        label: "Bí Bảo (Mystery Treasure)",
        scalarFields: [
            { path: "skiLvl", label: "Skill Level", min: 0 },
            { path: "skiPt", label: "Skill Point", min: 0 },
        ],
    },
    {
        featureKey: "deco_hole",
        label: "Lỗ Trang Trí (Deco Hole)",
    },
    {
        featureKey: "explorer_medal",
        label: "Huy Chương Thám Hiểm (Explorer Medal)",
        scalarFields: [
            { path: "level", label: "Level", min: 0, max: 100 },
            { path: "score", label: "Score", min: 0 },
        ],
    },
    {
        featureKey: "pet_pve",
        label: "Pet PVE",
        scalarFields: [
            { path: "ppvefloor", label: "PVE Floor", min: 0, max: 150 },
            { path: "freeTime", label: "Free Time", min: 0, max: 3 },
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
    0: { prefix: "", hex: "#FFFFFF", label: "Default" },
    1: { prefix: "Bình Thường", hex: "#FFFFFF", label: "White" },
    2: { prefix: "Cường Hóa", hex: "#22C55E", label: "Green" },
    3: { prefix: "Tinh Xảo", hex: "#3B82F6", label: "Blue" },
    4: { prefix: "Hoàn Mỹ", hex: "#D946EF", label: "Purple" },
    5: { prefix: "Trác Việt", hex: "#F59E0B", label: "Orange" },
}

export const EQUIP_SLOT_LABELS: Array<{ index: number; label: string }> = [
    { index: 0, label: "Mũ" },
    { index: 1, label: "Đai" },
    { index: 2, label: "Vũ khí" },
    { index: 3, label: "Áo" },
    { index: 4, label: "Quần" },
    { index: 5, label: "Trang sức 1" },
    { index: 6, label: "Trợ thủ" },
    { index: 7, label: "Dây chuyền" },
    { index: 8, label: "Nhẫn" },
    { index: 9, label: "Hộ vai" },
    { index: 10, label: "Trang sức 2" },
    { index: 11, label: "Giày" },
    { index: 12, label: "Găng thu thập" },
    { index: 13, label: "Phi hành" },
    { index: 14, label: "Thần khí chính" },
    { index: 15, label: "Thần khí phụ 1" },
    { index: 16, label: "Thần khí phụ 2" },
    { index: 17, label: "Thần khí phụ 3" },
    { index: 18, label: "Thần khí phụ 4" },
    { index: 19, label: "Thần khí phụ 5" },
    { index: 20, label: "Thời trang" },
    { index: 21, label: "Cánh" },
]
