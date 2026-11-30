"use client"

import {
    CharacterFieldForm,
    type CharacterField,
} from "../_components/character-field-form"

const BASE_FIELDS: CharacterField[] = [
    { key: "strength", label: "Força (STR)", dtoKey: "attStrength" },
    { key: "agility", label: "Agilidade (AGI)", dtoKey: "attAgility" },
    { key: "stamina", label: "Vitalidade (STA)", dtoKey: "attStamina" },
    {
        key: "intelligence",
        label: "Inteligência (INT)",
        dtoKey: "attIntelligence",
    },
    { key: "spirit", label: "Espírito (energia)", dtoKey: "attEnergy" },
    { key: "attrPoints", label: "Pontos de atributos", dtoKey: "attLastPoint" },
    { key: "hp", label: "HP atual", dtoKey: "currentHp" },
    { key: "mp", label: "MP atual", dtoKey: "currentMp" },
    { key: "sp", label: "SP atual", dtoKey: "currentSp" },
]

const APTITUDE_FIELDS: CharacterField[] = [
    { key: "aptStrength", label: "Aptidão de força", dtoKey: "aptStrength" },
    {
        key: "aptStrengthEvolution",
        label: "Evolução da aptidão de força",
        dtoKey: "aptStrengthEvolution",
    },
    { key: "aptAgility", label: "Aptidão de agilidade", dtoKey: "aptAgility" },
    {
        key: "aptAgilityEvolution",
        label: "Evolução da aptidão de agilidade",
        dtoKey: "aptAgilityEvolution",
    },
    { key: "aptStamina", label: "Aptidão de vitalidade", dtoKey: "aptStamina" },
    {
        key: "aptStaminaEvolution",
        label: "Evolução da aptidão de vitalidade",
        dtoKey: "aptStaminaEvolution",
    },
    {
        key: "aptIntelligence",
        label: "Aptidão de inteligência",
        dtoKey: "aptIntelligence",
    },
    {
        key: "aptIntelligenceEvolution",
        label: "Evolução da aptidão de inteligência",
        dtoKey: "aptIntelligenceEvolution",
    },
    { key: "aptEnergy", label: "Aptidão de energia", dtoKey: "aptEnergy" },
    {
        key: "aptEnergyEvolution",
        label: "Evolução da aptidão de energia",
        dtoKey: "aptEnergyEvolution",
    },
]

export function AttributesTab({
    char,
    playerId,
}: {
    char: Record<string, unknown>
    playerId: number
}) {
    return (
        <div className="space-y-6">
            <CharacterFieldForm
                title="Atributos"
                action="set_attributes"
                char={char}
                playerId={playerId}
                fields={BASE_FIELDS}
                columns={5}
                note="Stats are recalculated automatically after save."
            />
            <CharacterFieldForm
                title="Aptidões"
                action="set_attributes"
                char={char}
                playerId={playerId}
                fields={APTITUDE_FIELDS}
                columns={5}
            />
        </div>
    )
}
