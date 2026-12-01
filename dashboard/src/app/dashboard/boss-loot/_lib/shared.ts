export type BossLootKind = "all" | "ground" | "flying" | "daily_only"
export type BossLootTier = "all" | "normal" | "mythic" | "special"
export type BossLootSortBy = "nid" | "name" | "level" | "drop_count"
export type BossLootSortDir = "asc" | "desc"

export type BossLootQueryState = {
    search: string
    kind: BossLootKind
    tier: BossLootTier
    mapId: number | null
    minLevel: number | null
    maxLevel: number | null
    sortBy: BossLootSortBy
    sortDir: BossLootSortDir
    page: number
    pageSize: number
}

export const DEFAULT_BOSS_LOOT_QUERY: BossLootQueryState = {
    search: "",
    kind: "all",
    tier: "all",
    mapId: null,
    minLevel: null,
    maxLevel: null,
    sortBy: "nid",
    sortDir: "asc",
    page: 1,
    pageSize: 30,
}

export const BOSS_LOOT_KIND_LABELS: Record<BossLootKind, string> = {
    all: "Todos",
    ground: "Terrestre",
    flying: "Aéreo",
    daily_only: "Apenas diário",
}

export const BOSS_LOOT_TIER_LABELS: Record<BossLootTier, string> = {
    all: "Todas as categorias",
    normal: "Comum",
    mythic: "Mítico",
    special: "Especial",
}

export const BOSS_LOOT_RATE_MAX = 50000

export const BOSS_LOOT_REWARD_TYPES = [
    { value: 29, label: "Item comum" },
    { value: 19, label: "Equipamento" },
    { value: 508, label: "Item de missão (508)" },
    { value: 509, label: "Item de missão (509)" },
    { value: 550, label: "Pet item bag (550)" },
    { value: 30, label: "Moedas básicas (prata/ouro/honra)" },
    { value: 31, label: "Experiência" },
    { value: 35, label: "Moedas especiais (warSprite, heiyaoshiPoint, …)" },
] as const

export const BOSS_LOOT_BASIC_CURRENCY_OPTIONS = [
    { value: 0, key: "money", label: "Prata (Money)" },
    { value: 1, key: "gold", label: "Ouro (Gold)" },
    { value: 2, key: "honor", label: "Honra (Honor)" },
]
