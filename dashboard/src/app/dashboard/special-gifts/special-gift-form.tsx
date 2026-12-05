"use client"

import { useState } from "react"

export default function SpecialGiftForm() {
    const [itemId, setItemId] = useState("")
    const [quantity, setQuantity] = useState("1")
    const [duration, setDuration] = useState("60")
    return (
        <section className="max-w-xl space-y-4 rounded-lg border bg-card p-5">
            <h2 className="text-lg font-semibold">Nova distribuição</h2>
            <p role="status" className="rounded-md border p-3 text-sm">Distribuição em manutenção. Nenhum presente será enviado nesta etapa.</p>
            <label className="block space-y-1">
                <span>ID do item consumível</span>
                <input className="w-full rounded-md border bg-background p-2" type="number" min="1" step="1" value={itemId} onChange={e => setItemId(e.target.value)} />
            </label>
            <label className="block space-y-1">
                <span>Quantidade por personagem (1 a 100)</span>
                <input className="w-full rounded-md border bg-background p-2" type="number" min="1" max="100" step="1" value={quantity} onChange={e => setQuantity(e.target.value)} />
            </label>
            <label className="block space-y-1">
                <span>Prazo para resgate em minutos (1 a 1440)</span>
                <input className="w-full rounded-md border bg-background p-2" type="number" min="1" max="1440" step="1" value={duration} onChange={e => setDuration(e.target.value)} />
            </label>
            <p className="text-sm text-muted-foreground">Item vinculado. Um resgate por personagem e distribuição.</p>
            <button type="button" disabled className="rounded-md bg-primary px-4 py-2 text-primary-foreground opacity-50">Distribuir presente (bloqueado)</button>
        </section>
    )
}
