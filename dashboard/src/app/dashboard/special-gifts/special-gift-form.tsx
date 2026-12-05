"use client"

import { useState } from "react"

export default function SpecialGiftForm() {
    const [itemId, setItemId] = useState("")
    const [search, setSearch] = useState("")
    const [items, setItems] = useState<{item_id: number; name: string; max_stack: number}[]>([])
    const [selected, setSelected] = useState<{item_id: number; name: string; max_stack: number} | null>(null)
    const [message, setMessage] = useState("")
    const [busy, setBusy] = useState(false)
    async function findItems() {
        setBusy(true)
        setItems([])
        setMessage("")
        try {
            const response = await fetch("/api/special-gifts?search=" + encodeURIComponent(search), { cache: "no-store" })
            if (!response.ok) throw new Error()
            const data = await response.json()
            setItems(data.items)
            if (!data.items.length) setMessage("Nenhum item encontrado.")
        } catch {
            setMessage("Não foi possível consultar o catálogo.")
        } finally {
            setBusy(false)
        }
    }
    const [quantity, setQuantity] = useState("1")
    const [duration, setDuration] = useState("60")
    return (
        <section className="max-w-xl space-y-4 rounded-lg border bg-card p-5">
            <h2 className="text-lg font-semibold">Nova distribuição</h2>
            <p role="status" className="rounded-md border p-3 text-sm">Distribuição em manutenção. Nenhum presente será enviado nesta etapa.</p>
            <label className="block space-y-1">
                <span>Pesquisar item por nome ou ID</span>
                <input className="w-full rounded-md border bg-background p-2" value={search} onChange={e => setSearch(e.target.value)} />
            </label>
            <button type="button" disabled={busy || !search.trim()} onClick={findItems} className="rounded-md border px-4 py-2">Pesquisar</button>
            <p role="status" className="text-sm">{busy ? "Consultando..." : message}</p>
            <div className="max-h-60 space-y-1 overflow-y-auto">
                {items.map(item => <button key={item.item_id} type="button" className="block w-full rounded border p-2 text-left" onClick={() => { setSelected(item); setItemId(String(item.item_id)); setQuantity("1") }}>{item.name} — ID {item.item_id}</button>)}
            </div>
            {selected && <p className="text-sm">Selecionado: {selected.name} (ID {itemId}). Pilha máxima: {selected.max_stack}.</p>}
            <label className="block space-y-1">
                <span>Quantidade por personagem (1 a 100)</span>
                <input className="w-full rounded-md border bg-background p-2" type="number" min="1" max={Math.min(100, selected?.max_stack || 100)} step="1" value={quantity} onChange={e => setQuantity(e.target.value)} />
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
