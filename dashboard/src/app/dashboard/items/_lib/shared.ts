"use client"

import type { GemOption, ItemBrowserRow } from "@/services/item.service"

export type ItemQueryState = {
    search: string
    kind: string
    templateType: string
    sortBy:
        | "item_id"
        | "name"
        | "item_type"
        | "icon_id"
        | "required_level"
        | "max_stack"
        | "template_type"
        | "use_type"
        | "kind"
        | "bind_type"
        | "template_level"
    sortDir: "asc" | "desc"
    page: number
    pageSize: number
}

export type EditablePropSlot = "main1" | "main2" | "prop1" | "prop2" | "active"

export type EditablePropLine = {
    slot: EditablePropSlot
    label: string
    type: string
    value: string
}

type LabelOption = {
    value: number
    label: string
}

export type QilingDraftLine = {
    slot: 0 | 1 | 2
    type: string
    value: string
    max: string
}

export const DEFAULT_ITEMS_QUERY: ItemQueryState = {
    search: "",
    kind: "all",
    templateType: "all",
    sortBy: "item_id",
    sortDir: "asc",
    page: 1,
    pageSize: 20,
}

export const PAGE_SIZE_OPTIONS = [20, 30, 60, 100, 200]

const DEFAULT_QUALITY_OPTIONS = [0, 5, 8, 12, 15, 20]

export const QUALITY_LABELS: Record<number, string> = {
    0: "Comum",
    5: "C",
    8: "B",
    12: "A",
    15: "S",
    20: "SSS",
}

export const ITEM_KIND_LABELS: Record<number, string> = {
    1: "Armas",
    2: "Acessórios",
    3: "Equipamentos",
    4: "Joias",
    5: "Item",
    6: "Material",
    7: "Mascote",
    8: "Arma divina",
    9: "Equipamentos de mascote",
    10: "Voo",
    11: "Traje",
    12: "Ferramentas",
    13: "Asas",
    14: "Penas",
}

export const ITEM_TYPE_LABELS: Record<number, string> = {
    100: "Maça",
    101: "Cajado",
    102: "Pistola",
    103: "Espada",
    104: "Alaúde",
    105: "Bastão",
    200: "Escudo",
    201: "Livro",
    202: "Braçadeira",
    203: "Adaga",
    204: "Arco",
    205: "Luvas",
    300: "Elmo",
    301: "Armadura",
    302: "Calça",
    303: "Cinto",
    304: "Bota",
    305: "Ombreira",
    400: "Colar",
    401: "Anel",
    402: "Acessório 1",
    403: "Acessório 2",
    500: "Pergaminho",
    501: "Poção",
    502: "Alimentos",
    503: "Gema",
    504: "Cristal de aprimoramento",
    505: "Livro de habilidades",
    506: "Técnica secreta",
    507: "Material de refinamento",
    508: "Item de missão",
    509: "Chave",
    510: "Cristal azul profundo",
    511: "Cristal vermelho profundo",
    512: "Aprimoramento de equipamento de mascote",
    513: "Reparo de equipamento de mascote",
    514: "Pedra de Transmutação Divina",
    515: "Equipamento de pesca",
    516: "Receita de criação",
    517: "Bolsa prática",
    518: "Aprimoramento de asas",
    519: "Redefinição de atributos MW",
    520: "Item-alvo",
    521: "Manual do Espírito Guardião",
    522: "Etapa oito MW",
    523: "Ascensão",
    524: "Selo",
    527: "Pavilhão do Qilin",
    550: "Outros",
    551: "Adicionar estrela",
    552: "Velocidade de estrelas",
    600: "Diamante",
    601: "Metal",
    602: "Madeira",
    603: "Jade",
    604: "Tecido",
    605: "Couro",
    610: "Peixes",
    611: "Produtos agrícolas",
    612: "Ervas medicinais",
    700: "Personagem humano",
    701: "Tipo besta",
    702: "Tipo planta",
    703: "Tipo máquina",
    704: "Tipo demônio",
    705: "Tipo dragão",
    800: "Arma divina principal",
    801: "Arma divina secundária",
    900: "Chifre",
    901: "Anel",
    902: "Sino",
    903: "Asas",
    904: "Armadura",
    905: "Ombro",
    906: "Atributo I",
    907: "Atributo II",
    1000: "Voo",
    1100: "Traje",
    1200: "Luvas de coleta",
    1201: "Vara de pesca",
    1300: "Asas",
    1400: "Receita de fusão de penas",
    1401: "Pena tipo A",
    1402: "Pena tipo B",
    1403: "Pena tipo C",
    1404: "Pena tipo D",
}

export const KIND_TO_TYPES: Record<number, number[]> = {
    1: [100, 101, 102, 103, 104, 105],
    2: [200, 201, 202, 203, 204, 205],
    3: [300, 301, 302, 303, 304, 305],
    4: [400, 401, 402, 403],
    5: [500, 501, 502, 503, 504, 505, 506, 507, 508, 509, 510, 511, 512, 513, 514, 515, 516, 517, 518, 519, 520, 521, 522, 523, 524, 527, 550, 551, 552],
    6: [600, 601, 602, 603, 604, 605, 610, 611, 612],
    7: [700, 701, 702, 703, 704, 705],
    8: [800, 801],
    9: [900, 901, 902, 903, 904, 905, 906, 907],
    10: [1000],
    11: [1100],
    12: [1200, 1201],
    13: [1300],
    14: [1400, 1401, 1402, 1403, 1404],
}

export function getTypesForKind(kind: number): number[] {
    return KIND_TO_TYPES[kind] || []
}

export const USE_TYPE_LABELS: Record<number, string> = {
    0: "Padrão",
    1: "Suporte",
    2: "Habilidade",
    3: "Recuperação",
    4: "Material",
}

export const BIND_TYPE_LABELS: Record<number, string> = {
    0: "Livre",
    1: "Vinculado ao coletar",
    2: "Vinculado ao equipar",
}

export const KIND_LABELS: Record<number, string> = {
    1: "Armas",
    2: "Acessórios",
    3: "Equipamentos",
    4: "Joias",
    5: "Item",
    6: "Material",
    7: "Mascote",
    8: "Arma divina",
    9: "Equipamentos de mascote",
    10: "Voo",
    11: "Traje",
    12: "Ferramentas",
    13: "Asas",
    14: "Penas",
}

export const PROP_TYPE_OPTIONS: LabelOption[] = [
    { value: 1, label: "HP máximo" },
    { value: 2, label: "MP máximo" },
    { value: 3, label: "Energia" },
    { value: 4, label: "Ataque físico" },
    { value: 5, label: "Ataque mágico" },
    { value: 6, label: "Defesa física" },
    { value: 7, label: "Defesa mágica" },
    { value: 8, label: "Precisão" },
    { value: 9, label: "Esquiva" },
    { value: 10, label: "Contra-ataque" },
    { value: 11, label: "Velocidade" },
    { value: 12, label: "Combo" },
    { value: 13, label: "Crítico" },
    { value: 14, label: "Penetração de armadura" },
    { value: 20, label: "STR" },
    { value: 21, label: "AGI" },
    { value: 22, label: "INT" },
    { value: 23, label: "STA" },
    { value: 24, label: "Max HP (%)" },
    { value: 25, label: "Max MP (%)" },
    { value: 26, label: "Taxa de reviver" },
    { value: 27, label: "Resistência a crítico" },
    { value: 28, label: "Resistência a efeitos negativos" },
    { value: 29, label: "Resistência à penetração" },
]

export const ACTIVE_PROP_OPTIONS: LabelOption[] = [
    { value: 1, label: "Ataque físico" },
    { value: 2, label: "Ataque mágico" },
    { value: 3, label: "Crítico" },
    { value: 4, label: "Penetração de armadura" },
    { value: 5, label: "Redução de dano físico" },
    { value: 6, label: "Redução de dano mágico" },
    { value: 7, label: "Redução de dano" },
    { value: 8, label: "Bônus de HP" },
]

export const ELEMENT_OPTIONS: LabelOption[] = [
    { value: 0, label: "Nenhum" },
    { value: 1, label: "Luz" },
    { value: 2, label: "Trevas" },
    { value: 3, label: "Vento" },
    { value: 4, label: "Terra" },
    { value: 5, label: "Água" },
    { value: 6, label: "Fogo" },
]

export const QILING_PROP_OPTIONS: LabelOption[] = [
    { value: 1, label: "HP máximo" },
    { value: 2, label: "MP máximo" },
    { value: 4, label: "Ataque físico" },
    { value: 5, label: "Ataque mágico" },
    { value: 6, label: "Defesa física" },
    { value: 7, label: "Defesa mágica" },
    { value: 8, label: "Precisão" },
    { value: 9, label: "Esquiva" },
    { value: 10, label: "Contra-ataque" },
    { value: 11, label: "Velocidade" },
    { value: 12, label: "Combo" },
    { value: 13, label: "Crítico" },
    { value: 14, label: "Penetração de armadura" },
    { value: 31, label: "Resistência a crítico" },
    { value: 32, label: "Debuff Accuracy" },
    { value: 34, label: "Immunity" },
    { value: 58, label: "Resistência a efeitos negativos" },
    { value: 59, label: "Final Phys DMG Red" },
    { value: 60, label: "Final Magic DMG Red" },
    { value: 61, label: "Resistência à penetração" },
    { value: 62, label: "Final Phys DMG Boost" },
    { value: 63, label: "Final Magic DMG Boost" },
    { value: 71, label: "Crit Rate" },
    { value: 72, label: "Crit Break" },
]

export const PRE_NAME_TYPE_OPTIONS: LabelOption[] = [
    { value: 0, label: "Nenhum" },
    { value: 1, label: "Normal" },
    { value: 2, label: "Aprimorado" },
    { value: 3, label: "Refinado" },
    { value: 4, label: "Perfeito" },
    { value: 5, label: "Excelente" },
]

const QILING_PROP_SUFFIX: Record<number, 1 | 2 | 3> = {
    1: 1,
    2: 1,
    4: 1,
    5: 1,
    6: 1,
    7: 1,
    8: 2,
    9: 2,
    10: 2,
    11: 1,
    13: 2,
    14: 2,
    31: 2,
    32: 2,
    34: 2,
    58: 2,
    59: 3,
    60: 3,
    61: 2,
    62: 3,
    63: 3,
    71: 2,
    72: 2,
}

const QILING_QUALITY_STEPS = [
    { minRatio: 1, label: "Laranja", color: "#FA5B05" },
    { minRatio: 0.41, label: "Roxo", color: "#FF33FF" },
    { minRatio: 0.24, label: "Azul", color: "#0066FF" },
    { minRatio: 0.11, label: "Verde", color: "#00FF00" },
    { minRatio: 0, label: "Branco", color: "#FFFFFF" },
] as const

export const PROP_SLOT_LABELS: Record<EditablePropSlot, string> = {
    main1: "Atributo principal 1",
    main2: "Atributo principal 2",
    prop1: "Atributo secundário 1",
    prop2: "Atributo secundário 2",
    active: "Alma",
}

export function parseCSVIntegers(raw: string): number[] {
    const tokens = String(raw || "")
        .split(/[,\n;]+/g)
        .map(value => value.trim())
        .filter(Boolean)

    const out: number[] = []
    for (const token of tokens) {
        const parsed = Number.parseInt(token, 10)
        if (!Number.isFinite(parsed) || parsed <= 0) {
            throw new Error(`Invalid positive integer value: ${token}`)
        }
        out.push(parsed)
    }
    return out
}

function buildPropLine(
    slot: EditablePropSlot,
    type = 0,
    value = 0
): EditablePropLine {
    return {
        slot,
        label: PROP_SLOT_LABELS[slot],
        type: String(type),
        value: String(value),
    }
}

export function getItemTypeLabel(itemType: number): string {
    return ITEM_TYPE_LABELS[itemType] || `Type ${itemType}`
}

export function getUseTypeLabel(useType: number): string {
    return USE_TYPE_LABELS[useType] || `Use ${useType}`
}

export function getBindTypeLabel(bindType: number): string {
    return BIND_TYPE_LABELS[bindType] || `Bind ${bindType}`
}

export function getTradableLabel(tradable: number): string {
    return tradable > 0 ? "Comercializável" : "Não comercializável"
}

export function getKindLabel(kind: number): string {
    return KIND_LABELS[kind] || ITEM_KIND_LABELS[kind] || `Kind ${kind}`
}

export function getTemplateTypeLabel(templateType: number): string {
    return ITEM_TYPE_LABELS[templateType] || `Type ${templateType}`
}

export function getTemplateTableLabel(
    tableID: number,
    tableName: string
): string {
    if (tableID === 19 || tableName === "equipt_template") {
        return "Equipamento"
    }
    if (tableID === 29 || tableName === "item_template") {
        return "Item"
    }
    return tableName || `Table ${tableID}`
}

export function getPropTypeLabel(propType: number): string {
    return (
        PROP_TYPE_OPTIONS.find(option => option.value === propType)?.label ||
        `Attribute #${propType}`
    )
}

export function getActivePropLabel(propType: number): string {
    return (
        ACTIVE_PROP_OPTIONS.find(option => option.value === propType)?.label ||
        `Soul #${propType}`
    )
}

export function getElementLabel(element: number): string {
    return (
        ELEMENT_OPTIONS.find(option => option.value === element)?.label ||
        `Element ${element}`
    )
}

export function getQilingPropLabel(propType: number): string {
    return (
        QILING_PROP_OPTIONS.find(option => option.value === propType)?.label ||
        `Qiling #${propType}`
    )
}

export function getPreNameTypeLabel(preNameType: number): string {
    return (
        PRE_NAME_TYPE_OPTIONS.find(option => option.value === preNameType)
            ?.label || `Prefix ${preNameType}`
    )
}

export function getPropOptionsForSlot(slot: EditablePropSlot): LabelOption[] {
    if (slot === "active") {
        return ACTIVE_PROP_OPTIONS
    }
    return PROP_TYPE_OPTIONS
}

export function buildDefaultQilingLines(): QilingDraftLine[] {
    return [0, 1, 2].map(slot => ({
        slot: slot as 0 | 1 | 2,
        type: "0",
        value: "0",
        max: "0",
    }))
}

export function buildDefaultPetStoneSlots(): boolean[] {
    return Array.from({ length: 6 }, () => false)
}

function parseDecimalInput(raw: string): number {
    const value = String(raw || "").trim()
    if (!value) {
        return 0
    }

    const parsed = Number.parseFloat(value)
    if (!Number.isFinite(parsed) || parsed < 0) {
        return 0
    }

    return parsed
}

function formatLooseNumber(value: number): string {
    if (!Number.isFinite(value)) {
        return "0"
    }

    if (Number.isInteger(value)) {
        return String(value)
    }

    return String(Number(value.toFixed(6)))
}

export function serializeSublimationFlag(input: {
    sublimeId: string
    sublimeElement: string
    sublimeAdd: string
}): string {
    const sublimeId = parseNonNegativeInteger(input.sublimeId, 0)
    const sublimeElement = parseNonNegativeInteger(input.sublimeElement, 0)
    const sublimeAdd = parseDecimalInput(input.sublimeAdd)

    if (sublimeId <= 0 && sublimeElement <= 0 && sublimeAdd <= 0) {
        return ""
    }

    return `{sublimeElement:${sublimeElement},sublimeAdd:${formatLooseNumber(sublimeAdd)},sublimeId:${sublimeId}}`
}

export function serializeQilingFlag(lines: QilingDraftLine[]): string {
    const entries: string[] = []

    for (let index = 0; index < lines.length; index += 1) {
        const line = lines[index]
        const type = parseNonNegativeInteger(line.type, 0)
        const value = parseDecimalInput(line.value)
        const max = parseDecimalInput(line.max)

        if (type <= 0 || max <= 0) {
            continue
        }

        entries.push(
            `${index}:{t:${type},v:${formatLooseNumber(value)},max:${formatLooseNumber(max)}}`
        )
    }

    return entries.length > 0 ? `{${entries.join(",")}}` : ""
}

export function serializePetStoneFlag(
    petStoneSlots: boolean[],
    petStoneSkillId: string
): string {
    const skillId = parseNonNegativeInteger(petStoneSkillId, 0)
    const normalizedSlots = Array.from({ length: 6 }, (_, index) =>
        Boolean(petStoneSlots[index])
    )

    if (skillId > 0) {
        normalizedSlots[0] = true
    }

    const entries: string[] = []
    for (let index = 0; index < normalizedSlots.length; index += 1) {
        if (!normalizedSlots[index]) {
            continue
        }

        const slot = index + 1
        if (slot === 1 && skillId > 0) {
            entries.push(`${slot}:[1,1,${skillId}]`)
            continue
        }

        entries.push(`${slot}:[1]`)
    }

    return entries.length > 0 ? `{${entries.join(",")}}` : ""
}

export function formatQilingValue(propType: number, rawValue: number): string {
    const suffix = QILING_PROP_SUFFIX[propType]

    if (suffix === 1) {
        return String(Math.ceil(rawValue))
    }

    if (suffix === 2) {
        return Number(rawValue).toFixed(3)
    }

    if (suffix === 3) {
        return `${Number(rawValue * 100).toFixed(3)}%`
    }

    return String(Math.ceil(rawValue))
}

export function getQilingTierMeta(
    value: number,
    max: number
): { label: string; color: string } {
    if (!Number.isFinite(value) || !Number.isFinite(max) || max <= 0) {
        return {
            label: "Branco",
            color: "#FFFFFF",
        }
    }

    const ratio = value / max
    const tier =
        QILING_QUALITY_STEPS.find(step => ratio >= step.minRatio) ||
        QILING_QUALITY_STEPS[QILING_QUALITY_STEPS.length - 1]

    return {
        label: tier.label,
        color: tier.color,
    }
}

export function isMagicWeaponPosition(position: number): boolean {
    return position >= 15 && position <= 20
}

export function getGemOptionLabel(gem: GemOption): string {
    return `${gem.name} (#${gem.itemId}) | Lv ${gem.gemLevel} | ${getPropTypeLabel(gem.statType)} +${gem.value}`
}

export function getQualityLabel(value: number): string {
    return QUALITY_LABELS[value] || `+${value}`
}

function normalizeQualityOptions(values: number[]): number[] {
    const set = new Set<number>()
    for (const value of values) {
        if (Number.isFinite(value) && value >= 0) {
            set.add(Math.trunc(value))
        }
    }

    return Array.from(set).sort((left, right) => left - right)
}

export function getItemQualityOptions(item: ItemBrowserRow | null): number[] {
    if (!item || item.itemType !== 1) {
        return [0]
    }

    const values =
        item.meta.randomQuality.length > 0
            ? item.meta.randomQuality
            : DEFAULT_QUALITY_OPTIONS
    return normalizeQualityOptions(values)
}

export function getDefaultQualityValue(item: ItemBrowserRow | null): string {
    const qualityOptions = getItemQualityOptions(item)
    if (qualityOptions.includes(0)) {
        return "0"
    }
    return String(qualityOptions[0] ?? 0)
}

export function buildDefaultPropLines(
    item: ItemBrowserRow | null
): EditablePropLine[] {
    const stats = item?.meta.stats || []

    return [
        buildPropLine("main1", stats[0]?.type || 0, stats[0]?.value || 0),
        buildPropLine("main2", stats[1]?.type || 0, stats[1]?.value || 0),
        buildPropLine("prop1", stats[2]?.type || 0, stats[2]?.value || 0),
        buildPropLine("prop2", stats[3]?.type || 0, stats[3]?.value || 0),
        buildPropLine("active", stats[4]?.type || 0, stats[4]?.value || 0),
    ]
}

export function parseNonNegativeInteger(raw: string, fallback = 0): number {
    const parsed = Number.parseInt(String(raw || "").trim(), 10)
    if (!Number.isFinite(parsed) || parsed < 0) {
        return fallback
    }
    return parsed
}

export function buildDefaultGemSlots(
    item: ItemBrowserRow | null,
    holeCount?: number
): string[] {
    const resolvedHoleCount = holeCount ?? item?.meta.socketCount ?? 0
    const socketCount = Math.max(0, Math.min(10, resolvedHoleCount))
    return Array.from({ length: socketCount }, () => "")
}

export function resizeGemSlots(current: string[], holeCount: number): string[] {
    const safeHoleCount = Math.max(0, Math.min(10, holeCount))
    return Array.from(
        { length: safeHoleCount },
        (_, index) => current[index] || ""
    )
}

export function isEquipmentItem(item: ItemBrowserRow | null): boolean {
    return item?.templateTableId === 19
}
