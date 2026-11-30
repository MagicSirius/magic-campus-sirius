"use client"

import {
    CharacterFieldForm,
    type CharacterField,
} from "../_components/character-field-form"

const FIELDS: CharacterField[] = [
    { key: "bagSlotNum", label: "Páginas da mochila", dtoKey: "bagSlotNum" },
    { key: "bankSlotNum", label: "Páginas do banco", dtoKey: "bankSlotNum" },
    { key: "petSlots", label: "Espaços de mascotes", dtoKey: "petSlots" },
    { key: "tempBagSlots", label: "Espaços da mochila extra", dtoKey: "tempBagSlots" },
    {
        key: "mxTempBagSlots",
        label: "Máximo de espaços da mochila extra",
        dtoKey: "mxTempBagSlots",
    },
]

export function ResourcesTab({
    char,
    playerId,
}: {
    char: Record<string, unknown>
    playerId: number
}) {
    const bagSlots = Number(char.bagSlots ?? char.bagSlotsBase ?? 0)
    const bankSlots = Number(char.bankSlots ?? char.bankSlotsBase ?? 0)

    return (
        <CharacterFieldForm
            title="Recursos"
            action="set_resources"
            char={char}
            playerId={playerId}
            fields={FIELDS}
            columns={5}
            description="A mochila possui páginas regulares de 1 a 7. O banco possui páginas de 1 a 5. Campos vazios são ignorados."
            note={`Cada página da mochila ou banco equivale a 30 espaços. As páginas 8 e 9 são reservadas a missões e mascotes. Totais atuais: mochila ${bagSlots}, banco ${bankSlots}.`}
        />
    )
}
