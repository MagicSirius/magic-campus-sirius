export const BOX_ITEM_ALLOWED_KIND = 5

export const BOX_ITEM_TYPE_OPTIONS = [
    { value: 500, label: "500 - Pergaminho" },
    { value: 501, label: "501 - Poção" },
    { value: 502, label: "502 - Alimentos" },
    { value: 503, label: "503 - Gema" },
    { value: 504, label: "504 - Cristal de aprimoramento" },
    { value: 505, label: "505 - Livro de habilidades" },
    { value: 506, label: "506 - Técnica secreta" },
    { value: 507, label: "507 - Material de refinamento" },
    { value: 508, label: "508 - Item de missão" },
    { value: 509, label: "509 - Chave" },
    { value: 510, label: "510 - Cristal Azul Profundo" },
    { value: 511, label: "511 - Cristal Vermelho Profundo" },
    { value: 512, label: "512 - Aprimoramento de equipamento de mascote" },
    { value: 513, label: "513 - Reparo de equipamento de mascote" },
    { value: 514, label: "514 - Pedra de Transmutação Divina" },
    { value: 515, label: "515 - Equipamento de pesca" },
    { value: 516, label: "516 - Receita de criação" },
    { value: 517, label: "517 - Bolsa utilitária" },
    { value: 518, label: "518 - Aprimoramento de asas" },
    { value: 519, label: "519 - MW Prop Reset" },
    { value: 520, label: "520 - Target Item" },
    { value: 521, label: "521 - Manual do Espírito Guardião" },
    { value: 522, label: "522 - MW Stage Eight" },
    { value: 523, label: "523 - Ascensão" },
    { value: 524, label: "524 - Selo" },
    { value: 527, label: "527 - Pavilhão do Qilin" },
    { value: 550, label: "550 - Outros" },
    { value: 551, label: "551 - Adicionar estrela" },
    { value: 552, label: "552 - Velocidade das estrelas" },
] as const

export const BOX_ITEM_ALLOWED_TYPES = BOX_ITEM_TYPE_OPTIONS.map(
    option => option.value
)

export function normalizeBoxItemTemplateType(
    value: number | null
): number | null {
    if (value === null || !Number.isFinite(value)) {
        return null
    }

    const normalized = Math.trunc(value)
    return BOX_ITEM_ALLOWED_TYPES.some(
        allowedType => allowedType === normalized
    )
        ? normalized
        : null
}
