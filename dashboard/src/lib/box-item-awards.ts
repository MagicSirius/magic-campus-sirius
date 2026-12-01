export type BoxItemAwardType = 12 | 19 | 29 | 30 | 31 | 32 | 33 | 34 | 35

export type BoxItemAwardPayload = Record<string, unknown>

export const BOX_ITEM_AWARD_GUARANTEED_KEY = "guaranteed"

export const BOX_ITEM_AWARD_TYPE_OPTIONS = [
    { value: "29", label: "Item" },
    { value: "19", label: "Trang bị" },
    { value: "12", label: "Pet" },
    { value: "30", label: "Bạc / vàng / danh vọng" },
    { value: "35", label: "Pontos / moedas do jogo" },
    { value: "31", label: "Kinh nghiệm" },
    { value: "32", label: "Buff" },
    { value: "33", label: "Danh hiệu" },
    { value: "34", label: "Habilidade" },
] as const

export const BOX_ITEM_CURRENCY_OPTIONS = [
    { value: "0", label: "Bạc" },
    { value: "1", label: "Vàng" },
    { value: "2", label: "Danh vọng" },
] as const

export const BOX_ITEM_GAME_CURRENCY_OPTIONS = [
    { value: "1", label: "Pontos da arena (btPnt)" },
    { value: "2", label: "Medalha do Cão (dogM)" },
    { value: "3", label: "Medalha de Aquiles (cbM)" },
    { value: "7", label: "Medalha da Aliança (act)" },
    { value: "10", label: "Pontos de Ano-Novo (yuandan)" },
    { value: "11", label: "Pontos do Festival da Primavera (lyP14)" },
    { value: "12", label: "Pontos do Dia dos Namorados (vtP14)" },
    { value: "13", label: "Pontos do Festival das Lanternas (ltP14)" },
    { value: "14", label: "Pontos do Dia do Trabalho (lbP14)" },
    { value: "15", label: "Pontos de pesca (fishPnt)" },
    { value: "16", label: "Pontos do Festival Qixi (xP23)" },
    { value: "17", label: "Pontos de verão (smP14)" },
    { value: "18", label: "Pontos de aniversário (thBirthPnt5)" },
    { value: "19", label: "Pontos da arena de mascotes (paPnt)" },
    { value: "20", label: "Cống hiến bang hội (guildContrib)" },
    { value: "21", label: "Contribuição por doação (donateContrib)" },
    { value: "22", label: "Pontos de Natal (christmas)" },
    { value: "25", label: "Pontos do Dia Nacional (nationalDayPnt)" },
    { value: "26", label: "Fragmentos de montaria (petChip)" },
    { value: "29", label: "Pontos da Copa do Mundo (wcPnt18)" },
    { value: "30", label: "Vàng World Cup (wcPnt18gold)" },
    { value: "31", label: "Pontos olímpicos (a5Pnt)" },
    { value: "49", label: "Pontos de aniversário do jogo (anni2017)" },
    { value: "58", label: "Pontos do Festival dos Solteiros (d11Pnt2020)" },
    { value: "60", label: "Pontos ShowTime (explorerPnt)" },
    { value: "61", label: "Vàng Shop (shishangdian)" },
    { value: "62", label: "Pontos de consumo do aniversário (st2312Pnt)" },
    { value: "64", label: "MC Beans (mcbeans)" },
    { value: "65", label: "Pontos do evento Arena de Mascotes (petPK_202504)" },
    { value: "69", label: "Pontos ShowTime 2 (txkc2508p)" },
    { value: "73", label: "Bụi Ma Thuật (magiccystalrec)" },
    { value: "74", label: "Cristal Eterno (magiccystalpre)" },
    { value: "75", label: "Cristal Supremo (magiccystallimit)" },
    { value: "200", label: "Vệ Sĩ Pet Ra (petguardout)" },
    { value: "201", label: "Vệ Sĩ Pet Vào (petguardin)" },
    { value: "213", label: "Kết Tinh Trí Thạch (wisdonCrystal)" },
    { value: "214", label: "Pontos de coragem (couragePoint)" },
    { value: "215", label: "Kết Tinh Thần Bí (mysteryCrystal)" },
    { value: "216", label: "Prata mística (decoSilver)" },
    { value: "217", label: "EXP de runas (runeExp)" },
    { value: "218", label: "Ma Lực Chi Tinh (rebatepoint)" },
    { value: "219", label: "Pontos de herói (heroScore2507)" },
    { value: "220", label: "Elemento de alta energia (yijieElement)" },
    { value: "221", label: "Kẹo Giáng Sinh (xmCandy24)" },
    { value: "222", label: "Pontos de recompensa de evento (xcds2403p)" },
    { value: "223", label: "Pontos de troca (exPoint)" },
    { value: "224", label: "Pontos (point)" },
    { value: "225", label: "Medalha do Guerreiro (threePvpPnt)" },
    { value: "226", label: "Pedra da Alma Verdadeira (realSoulStone)" },
    { value: "227", label: "Kết Tinh Thần Dụ (realSoulCrystal)" },
    { value: "228", label: "Lộ Thu Thập (realSoulWater)" },
    { value: "229", label: "Dũng Khí Thạch (warSprite)" },
    { value: "230", label: "Ý Chí Thạch (battleSprite)" },
    { value: "231", label: "Energia monstruosa (monsterHeart)" },
    { value: "232", label: "Cristal do Coração (mhjingshi)" },
    { value: "233", label: "Hắc Diệu Thạch (heiyaoshiPoint)" },
    { value: "234", label: "Tinh Hoa Hắc Diệu Thạch (heiyaoshiPoint2)" },
    { value: "235", label: "Tụ Linh Thạch (energyStone)" },
    { value: "236", label: "Energia natural (npPnt)" },
    { value: "237", label: "Pontos elementais (elementPnt)" },
    { value: "238", label: "Pontos de PvE de mascotes (pvePoint)" },
    { value: "239", label: "Pontos de selos de pedra (stoneSealPoint)" },
    { value: "240", label: "Pontos da Constelação (starPnt)" },
] as const

const BOX_ITEM_AWARD_QUALITY_COLOR_LABELS = [
    "Trắng",
    "Xanh lá",
    "Azul",
    "Tím",
    "Cam",
] as const

const BOX_ITEM_AWARD_PRE_NAME_TYPE_LABELS = [
    "None",
    "Normal",
    "Aprimoramento",
    "Tinh Xảo",
    "Hoàn Mỹ",
    "Trác Việt",
] as const

export function normalizeBoxItemAwardType(
    value: unknown,
    fallback: BoxItemAwardType = 29
): BoxItemAwardType {
    const numeric =
        typeof value === "number"
            ? Math.trunc(value)
            : Number.parseInt(String(value ?? ""), 10)
    switch (numeric) {
        case 12:
        case 19:
        case 29:
        case 30:
        case 31:
        case 32:
        case 33:
        case 34:
        case 35:
            return numeric
        default:
            return fallback
    }
}

export function normalizeBoxItemAwardPayload(
    value: unknown
): BoxItemAwardPayload {
    if (!value || Array.isArray(value) || typeof value !== "object") {
        return {}
    }

    return Object.fromEntries(
        Object.entries(value as Record<string, unknown>).filter(
            ([key]) => key.trim().length > 0
        )
    )
}

export function boxItemAwardTypeName(type: number): string {
    switch (normalizeBoxItemAwardType(type)) {
        case 12:
            return "Pet"
        case 19:
            return "Trang bị"
        case 30:
            return "Bạc / vàng / danh vọng"
        case 31:
            return "Kinh nghiệm"
        case 32:
            return "Buff"
        case 33:
            return "Danh hiệu"
        case 34:
            return "Habilidade"
        case 35:
            return "Pontos do jogo"
        default:
            return "Item"
    }
}

export function boxItemAwardUsesLookup(type: number): boolean {
    const normalized = normalizeBoxItemAwardType(type)
    return (
        normalized === 12 ||
        normalized === 19 ||
        normalized === 29 ||
        normalized === 32 ||
        normalized === 33 ||
        normalized === 34
    )
}

export function boxItemAwardUsesCurrencyOptions(type: number): boolean {
    return normalizeBoxItemAwardType(type) === 30
}

export function boxItemAwardUsesGameCurrencyOptions(type: number): boolean {
    return normalizeBoxItemAwardType(type) === 35
}

export function boxItemAwardIsExperience(type: number): boolean {
    return normalizeBoxItemAwardType(type) === 31
}

export function boxItemAwardUsesFixedCount(type: number): boolean {
    const normalized = normalizeBoxItemAwardType(type)
    return normalized === 33 || normalized === 34
}

export function boxItemAwardSupportsQuality(type: number): boolean {
    const normalized = normalizeBoxItemAwardType(type)
    return normalized === 12 || normalized === 19 || normalized === 29
}

export function boxItemAwardSupportsPreNameType(type: number): boolean {
    return normalizeBoxItemAwardType(type) === 19
}

export function boxItemAwardLookupPlaceholder(type: number): string {
    switch (normalizeBoxItemAwardType(type)) {
        case 12:
            return "Selecionar mascote..."
        case 19:
            return "Selecionar equipamento..."
        case 32:
            return "Selecionar efeito..."
        case 33:
            return "Selecionar título..."
        case 34:
            return "Selecionar habilidade..."
        default:
            return "Selecionar item..."
    }
}

export function boxItemCurrencyName(awardId: number): string {
    switch (awardId) {
        case 0:
            return "Bạc"
        case 1:
            return "Vàng"
        case 2:
            return "Danh vọng"
        default:
            return `Tiền tệ #${awardId}`
    }
}

export function boxItemAwardFallbackName(
    type: number,
    awardId: number
): string {
    switch (normalizeBoxItemAwardType(type)) {
        case 12:
            return awardId > 0 ? `Pet #${awardId}` : "Pet"
        case 19:
            return awardId > 0 ? `Trang bị #${awardId}` : "Trang bị"
        case 30:
            return boxItemCurrencyName(awardId)
        case 31:
            return "Kinh nghiệm"
        case 32:
            return awardId > 0 ? `Buff #${awardId}` : "Buff"
        case 33:
            return awardId > 0 ? `Danh hiệu #${awardId}` : "Danh hiệu"
        case 34:
            return awardId > 0 ? `Habilidade #${awardId}` : "Habilidade"
        case 35:
            return boxItemGameCurrencyName(awardId)
        default:
            return awardId > 0 ? `Item #${awardId}` : "Item"
    }
}

export function boxItemAwardAllowsPersistedZeroAwardId(type: number): boolean {
    const normalized = normalizeBoxItemAwardType(type)
    return normalized === 30 || normalized === 31
}

export function boxItemGameCurrencyName(awardId: number): string {
    const match = BOX_ITEM_GAME_CURRENCY_OPTIONS.find(
        option => Number(option.value) === awardId
    )
    if (match) {
        return match.label
    }

    return awardId > 0 ? `Pontos do jogo #${awardId}` : "Pontos do jogo"
}

function normalizeAwardNumber(value: unknown, fallback = 0): number {
    if (typeof value === "number" && Number.isFinite(value))
        return Math.trunc(value)
    if (typeof value === "string" && value.trim()) {
        const parsed = Number.parseInt(value, 10)
        if (Number.isFinite(parsed)) return parsed
    }
    return fallback
}

export function normalizeBoxItemAwardQuality(value: unknown): number {
    return Math.min(25, Math.max(0, normalizeAwardNumber(value)))
}

export function normalizeBoxItemAwardPreNameType(value: unknown): number {
    return Math.min(5, Math.max(0, normalizeAwardNumber(value)))
}

function formatPetAwardGrowthLabel(quality: number): string {
    if (quality <= 0) {
        return "Padrão"
    }

    const growRate = quality / 10
    return Number.isInteger(growRate)
        ? `Crescimento x${growRate}`
        : `Crescimento x${growRate.toFixed(1)}`
}

function resolveBoxItemAwardQualityColorLabel(quality: number): string {
    if (quality <= 0) {
        return BOX_ITEM_AWARD_QUALITY_COLOR_LABELS[0]
    }

    const tierIndex = Math.min(
        BOX_ITEM_AWARD_QUALITY_COLOR_LABELS.length - 1,
        Math.floor((quality - 1) / 5)
    )

    return BOX_ITEM_AWARD_QUALITY_COLOR_LABELS[tierIndex]
}

export function boxItemAwardQualityLabel(
    type: number,
    quality: number
): string {
    const normalizedType = normalizeBoxItemAwardType(type)
    const normalizedQuality = normalizeBoxItemAwardQuality(quality)

    if (normalizedType === 12) {
        return formatPetAwardGrowthLabel(normalizedQuality)
    }

    return resolveBoxItemAwardQualityColorLabel(normalizedQuality)
}

export function boxItemAwardPreNameTypeLabel(preNameType: number): string {
    const normalizedPreNameType = normalizeBoxItemAwardPreNameType(preNameType)
    return (
        BOX_ITEM_AWARD_PRE_NAME_TYPE_LABELS[normalizedPreNameType] ||
        `Prefix ${normalizedPreNameType}`
    )
}
