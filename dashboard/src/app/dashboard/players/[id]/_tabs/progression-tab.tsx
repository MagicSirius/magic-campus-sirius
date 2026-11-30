"use client"

import { useState } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import {
    Card,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { usePlayerAction } from "@/hooks/use-player-detail"

function FieldGroup({
    label,
    value,
}: {
    label: string
    value: string | number | null | undefined
}) {
    const display =
        value === null || value === undefined || value === ""
            ? "-"
            : String(value)
    return (
        <div className="space-y-1 rounded-lg border border-border/60 bg-muted/20 p-3">
            <p className="text-xs uppercase tracking-wide text-muted-foreground">
                {label}
            </p>
            <p className="font-medium">{display}</p>
        </div>
    )
}

function addPositiveInt(
    payload: Record<string, number>,
    key: string,
    raw: string
) {
    if (raw.trim() === "") return
    const parsed = Math.trunc(Number(raw))
    if (Number.isFinite(parsed) && parsed >= 0) {
        payload[key] = parsed
    }
}

export function ProgressionTab({
    char,
    playerId,
}: {
    char: Record<string, unknown>
    playerId: number
}) {
    const action = usePlayerAction(playerId)
    const [levelDelta, setLevelDelta] = useState("")
    const [experienceDelta, setExperienceDelta] = useState("")
    const [soulLevel, setSoulLevel] = useState("")
    const [soulExp, setSoulExp] = useState("")
    const [soulPoints, setSoulPoints] = useState("")

    const handleApply = () => {
        const payload: Record<string, number> = {}
        const parsedLevelDelta = Math.trunc(Number(levelDelta))
        const parsedExperienceDelta = Math.trunc(Number(experienceDelta))

        if (
            levelDelta.trim() !== "" &&
            Number.isFinite(parsedLevelDelta) &&
            parsedLevelDelta > 0
        ) {
            payload.levelDelta = parsedLevelDelta
        }
        if (
            experienceDelta.trim() !== "" &&
            Number.isFinite(parsedExperienceDelta) &&
            parsedExperienceDelta > 0
        ) {
            payload.experienceDelta = parsedExperienceDelta
        }

        if (Object.keys(payload).length === 0) {
            toast.error("Informe uma quantidade positiva de níveis ou experiência")
            return
        }

        action.mutate(
            { action: "advance_progression", payload },
            {
                onSuccess: () => {
                    setLevelDelta("")
                    setExperienceDelta("")
                },
            }
        )
    }

    const handleSetProgression = () => {
        const payload: Record<string, number> = {}
        addPositiveInt(payload, "soulLevel", soulLevel)
        addPositiveInt(payload, "soulExp", soulExp)
        addPositiveInt(payload, "soulPoints", soulPoints)

        if (Object.keys(payload).length === 0) {
            toast.error("Informe pelo menos um valor de alma")
            return
        }

        action.mutate(
            { action: "set_progression", payload },
            {
                onSuccess: () => {
                    setSoulLevel("")
                    setSoulExp("")
                    setSoulPoints("")
                },
            }
        )
    }

    return (
        <div className="space-y-6">
            <Card>
                <CardHeader className="pb-3">
                    <CardTitle className="text-base">
                        Progressão atual
                    </CardTitle>
                </CardHeader>
                <CardContent>
                    <div className="grid gap-3 md:grid-cols-2">
                        <FieldGroup
                            label="Nível"
                            value={char.level as number}
                        />
                        <FieldGroup
                            label="Experiência"
                            value={char.experience as number}
                        />
                        <FieldGroup
                            label="Nível da alma"
                            value={char.soulLevel as number}
                        />
                        <FieldGroup
                            label="Experiência da alma"
                            value={char.soulExp as number}
                        />
                        <FieldGroup
                            label="Pontos de alma"
                            value={char.soulPoints as number}
                        />
                    </div>
                </CardContent>
            </Card>

            <Card>
                <CardHeader className="pb-3">
                    <CardTitle className="text-base">
                        Ações de progressão
                    </CardTitle>
                    <CardDescription>
                        Use apenas valores positivos. Aumentar nível parte do nível atual. Adicionar experiência soma ao valor atual.
                    </CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                    <div className="grid gap-4 md:grid-cols-2">
                        <div className="space-y-1">
                            <Label className="text-xs">Aumentar nível</Label>
                            <Input
                                type="number"
                                min={1}
                                placeholder="Níveis a ganhar"
                                value={levelDelta}
                                onChange={e => setLevelDelta(e.target.value)}
                            />
                        </div>
                        <div className="space-y-1">
                            <Label className="text-xs">Adicionar experiência</Label>
                            <Input
                                type="number"
                                min={1}
                                placeholder="Experiência a adicionar"
                                value={experienceDelta}
                                onChange={e =>
                                    setExperienceDelta(e.target.value)
                                }
                            />
                        </div>
                    </div>
                    <p className="rounded-lg border border-amber-200/60 bg-amber-50/50 px-3 py-2 text-xs text-amber-900 dark:border-amber-900/40 dark:bg-amber-950/30 dark:text-amber-200">
                        Aumentar nível uses the server progression helper and clears
                        current exp before any added exp is applied. Adicionar experiência
                        uses the server experience gain flow, so level-ups still
                        follow server rules.
                    </p>
                    <Button
                        size="sm"
                        onClick={handleApply}
                        disabled={action.isPending}
                    >
                        Aplicar progressão
                    </Button>
                </CardContent>
            </Card>

            <Card>
                <CardHeader className="pb-3">
                    <CardTitle className="text-base">
                        Definir progressão (direta)
                    </CardTitle>
                    <CardDescription>
                        Defina os valores de treinamento da alma. Campos vazios mantêm o valor atual.
                    </CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                    <div className="grid gap-4 md:grid-cols-3">
                        <div className="space-y-1">
                            <Label className="text-xs">Nível da alma</Label>
                            <Input
                                type="number"
                                min={0}
                                placeholder="Nível da alma"
                                value={soulLevel}
                                onChange={e => setSoulLevel(e.target.value)}
                            />
                        </div>
                        <div className="space-y-1">
                            <Label className="text-xs">Experiência da alma</Label>
                            <Input
                                type="number"
                                min={0}
                                placeholder="Experiência da alma"
                                value={soulExp}
                                onChange={e => setSoulExp(e.target.value)}
                            />
                        </div>
                        <div className="space-y-1">
                            <Label className="text-xs">Pontos de alma</Label>
                            <Input
                                type="number"
                                min={0}
                                placeholder="Pontos de alma"
                                value={soulPoints}
                                onChange={e => setSoulPoints(e.target.value)}
                            />
                        </div>
                    </div>
                    <p className="rounded-lg border border-amber-200/60 bg-amber-50/50 px-3 py-2 text-xs text-amber-900 dark:border-amber-900/40 dark:bg-amber-950/30 dark:text-amber-200">
                        This sets values directly, bypassing the level-up flow.
                        Pontos de alma is the same balance shown as Pha Lê (soulPnt)
                        in the Wallet tab.
                    </p>
                    <Button
                        size="sm"
                        onClick={handleSetProgression}
                        disabled={action.isPending}
                    >
                        Definir progressão
                    </Button>
                </CardContent>
            </Card>
        </div>
    )
}
