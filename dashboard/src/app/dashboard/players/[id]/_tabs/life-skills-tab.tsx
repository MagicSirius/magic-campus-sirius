"use client"

import {
    CharacterFieldForm,
    type CharacterField,
} from "../_components/character-field-form"

const FIELDS: CharacterField[] = [
    { key: "cookDex", label: "Proficiência em culinária", dtoKey: "cookDex" },
    { key: "fishDex", label: "Proficiência em pesca", dtoKey: "fishDex" },
    { key: "herbDex", label: "Proficiência em coleta de ervas", dtoKey: "herbDex" },
    { key: "medicineDex", label: "Proficiência em medicina", dtoKey: "medicineDex" },
    { key: "plantDex", label: "Proficiência em cultivo", dtoKey: "plantDex" },
]

export function LifeSkillsTab({
    char,
    playerId,
}: {
    char: Record<string, unknown>
    playerId: number
}) {
    return (
        <CharacterFieldForm
            title="Habilidades de vida"
            action="set_life_skills"
            char={char}
            playerId={playerId}
            fields={FIELDS}
            columns={5}
        />
    )
}
