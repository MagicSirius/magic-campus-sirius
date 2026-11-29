"use client"

import { useCallback, useEffect, useState } from "react"
import { Plus, RefreshCcw, Save, Trash2 } from "lucide-react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Switch } from "@/components/ui/switch"
import { Textarea } from "@/components/ui/textarea"
import { itemService, type ItemBrowserRow } from "@/services/item.service"

type Entry = { awardType: number; awardId: number; quantity: number; probability: number; bound: boolean; quality: number }
type RewardSet = { id: number; system_key: string; name: string; description: string; enabled: boolean; source_status: string; entries: Array<{ id: number; award_type: number; award_id: number; quantity: number; probability: number; bound: boolean; quality: number }> }
const systems = [{ value: "daily_signin", label: "Login diário" }, { value: "vip", label: "Login VIP" }, { value: "online_time", label: "Tempo online" }, { value: "event", label: "Eventos" }, { value: "ranking", label: "Rankings" }, { value: "quest", label: "Missões" }, { value: "pve", label: "PvE" }, { value: "gift_code", label: "Códigos de presente" }, { value: "activity", label: "Atividades" }]

export default function RewardCatalogPage() {
    const [sets, setSets] = useState<RewardSet[]>([])
    const [items, setItems] = useState<ItemBrowserRow[]>([])
    const [search, setSearch] = useState("")
    const [systemKey, setSystemKey] = useState("event")
    const [name, setName] = useState("")
    const [description, setDescription] = useState("")
    const [selectedItem, setSelectedItem] = useState("")
    const [quantity, setQuantity] = useState("1")
    const [probability, setProbability] = useState("100")
    const [bound, setBound] = useState(false)
    const [entries, setEntries] = useState<Entry[]>([])
    const [editingId, setEditingId] = useState<number | null>(null)
    const [loading, setLoading] = useState(false)

    const loadSets = useCallback(async () => {
        setLoading(true)
        try {
            const response = await fetch("/api/reward-catalog", { cache: "no-store" })
            const data = await response.json()
            if (!response.ok) throw new Error(data.message || "Falha ao carregar catálogo.")
            setSets(data.sets || [])
        } catch (error) { toast.error(error instanceof Error ? error.message : "Erro ao carregar.") }
        finally { setLoading(false) }
    }, [])

    const searchItems = useCallback(async () => {
        try {
            const result = await itemService.search({ search, page: 1, pageSize: 40, sortBy: "name", sortDir: "asc" })
            setItems(result.items || [])
        } catch { toast.error("Não foi possível consultar o catálogo de itens.") }
    }, [search])

    useEffect(() => { void loadSets() }, [loadSets])
    useEffect(() => { const timer = window.setTimeout(() => { void searchItems() }, 300); return () => window.clearTimeout(timer) }, [searchItems])

    function resetForm() {
        setEditingId(null); setName(""); setDescription(""); setSystemKey("event"); setEntries([])
    }
    function editSet(set: RewardSet) {
        setEditingId(set.id); setName(set.name); setDescription(set.description || ""); setSystemKey(set.system_key)
        setEntries((set.entries || []).map(e => ({ awardType: e.award_type, awardId: e.award_id, quantity: e.quantity, probability: Number(e.probability), bound: e.bound, quality: e.quality })))
    }
    function addItem() {
        const item = items.find(row => row.itemId === Number(selectedItem))
        const count = Number(quantity), chance = Number(probability)
        if (!item || !Number.isInteger(count) || count < 1 || !Number.isFinite(chance) || chance < 0 || chance > 100) {
            toast.error("Selecione um item e informe quantidade/probabilidade válidas."); return
        }
        setEntries(current => [...current, { awardType: 29, awardId: item.itemId, quantity: count, probability: chance, bound, quality: 0 }])
        setSelectedItem("")
    }
    async function saveSet() {
        if (!name.trim() || entries.length === 0) { toast.error("Informe um nome e adicione pelo menos uma recompensa."); return }
        const payload = { ...(editingId ? { id: editingId } : {}), systemKey, name, description, enabled: false, sourceStatus: "unverified", entries }
        try {
            const response = await fetch("/api/reward-catalog", { method: editingId ? "PUT" : "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(payload) })
            const data = await response.json()
            if (!response.ok) throw new Error(data.message || "Falha ao salvar.")
            toast.success("Conjunto de recompensas salvo como desativado.")
            resetForm(); await loadSets()
        } catch (error) { toast.error(error instanceof Error ? error.message : "Erro ao salvar.") }
    }
    async function toggleSet(set: RewardSet) {
        const payload = { id: set.id, systemKey: set.system_key, name: set.name, description: set.description, enabled: !set.enabled, sourceStatus: set.source_status, entries: (set.entries || []).map(e => ({ awardType: e.award_type, awardId: e.award_id, quantity: e.quantity, probability: Number(e.probability), bound: e.bound, quality: e.quality })) }
        try {
            const response = await fetch("/api/reward-catalog", { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify(payload) })
            const data = await response.json()
            if (!response.ok) throw new Error(data.message || "Falha ao atualizar.")
            await loadSets()
        } catch (error) { toast.error(error instanceof Error ? error.message : "Erro ao atualizar.") }
    }
    async function deleteSet(id: number) {
        if (!window.confirm("Excluir este conjunto de recompensas?")) return
        const response = await fetch(`/api/reward-catalog?id=${id}`, { method: "DELETE" })
        if (!response.ok) { toast.error("Não foi possível excluir."); return }
        toast.success("Conjunto excluído."); await loadSets()
    }

    return <div className="space-y-6">
        <div className="flex flex-wrap items-center justify-between gap-3">
            <div><h1 className="text-2xl font-semibold">Catálogo de recompensas</h1><p className="text-sm text-muted-foreground">Monte conjuntos com itens do jogo sem alterar os dados originais. Habilitar aqui apenas salva a configuração; cada sistema ainda precisa ser integrado ao servidor.</p></div>
            <Button variant="outline" onClick={() => void loadSets()} disabled={loading}><RefreshCcw className="mr-2 h-4 w-4" />Atualizar</Button>
        </div>
        <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_minmax(360px,1fr)]">
            <Card><CardHeader><CardTitle>{editingId ? "Editar conjunto" : "Novo conjunto"}</CardTitle><CardDescription>As novas configurações são salvas desativadas e não mudam o jogo até integração e ativação.</CardDescription></CardHeader>
                <CardContent className="space-y-4">
                    <div className="space-y-2"><Label>Sistema</Label><select className="h-10 w-full rounded-md border bg-background px-3 text-sm" value={systemKey} onChange={e => setSystemKey(e.target.value)}>{systems.map(s => <option key={s.value} value={s.value}>{s.label}</option>)}</select></div>
                    <div className="space-y-2"><Label>Nome do conjunto</Label><Input value={name} onChange={e => setName(e.target.value)} placeholder="Ex.: Evento de aniversário" /></div>
                    <div className="space-y-2"><Label>Descrição</Label><Textarea value={description} onChange={e => setDescription(e.target.value)} placeholder="Observações sobre esta configuração" /></div>
                    <div className="space-y-2"><Label>Pesquisar item no catálogo</Label><Input value={search} onChange={e => setSearch(e.target.value)} placeholder="Nome ou ID do item" /></div>
                    <div className="space-y-2"><Label>Item</Label><select className="h-10 w-full rounded-md border bg-background px-3 text-sm" value={selectedItem} onChange={e => setSelectedItem(e.target.value)}><option value="">Selecione um item</option>{items.map(item => <option key={item.itemId} value={item.itemId}>#{item.itemId} — {item.name}</option>)}</select></div>
                    <div className="grid grid-cols-2 gap-3"><div className="space-y-2"><Label>Quantidade</Label><Input type="number" min="1" value={quantity} onChange={e => setQuantity(e.target.value)} /></div><div className="space-y-2"><Label>Probabilidade (%)</Label><Input type="number" min="0" max="100" step="0.01" value={probability} onChange={e => setProbability(e.target.value)} /></div></div>
                    <div className="flex items-center justify-between rounded-md border p-3"><Label>Item vinculado</Label><Switch checked={bound} onCheckedChange={setBound} /></div>
                    <Button onClick={addItem} variant="outline" className="w-full"><Plus className="mr-2 h-4 w-4" />Adicionar recompensa</Button>
                    <div className="space-y-2">{entries.map((entry, index) => <div key={index} className="flex items-center justify-between gap-3 rounded-md border p-3 text-sm"><span>Item #{entry.awardId} × {entry.quantity} · {entry.probability}% {entry.bound ? "· Vinculado" : ""}</span><Button size="icon" variant="ghost" onClick={() => setEntries(current => current.filter((_, i) => i !== index))}><Trash2 className="h-4 w-4" /></Button></div>)}</div>
                    <div className="flex gap-2"><Button onClick={() => void saveSet()} className="flex-1"><Save className="mr-2 h-4 w-4" />Salvar desativado</Button><Button variant="outline" onClick={resetForm}>Limpar</Button></div>
                </CardContent>
            </Card>
            <Card><CardHeader><CardTitle>Conjuntos cadastrados</CardTitle><CardDescription>Configurações administrativas armazenadas no banco.</CardDescription></CardHeader><CardContent className="space-y-3">
                {sets.length === 0 ? <p className="text-sm text-muted-foreground">Nenhum conjunto cadastrado.</p> : sets.map(set => <div key={set.id} className="space-y-3 rounded-lg border p-4">
                    <div className="flex flex-wrap items-center justify-between gap-2"><div><p className="font-medium">{set.name}</p><p className="text-xs text-muted-foreground">{systems.find(s => s.value === set.system_key)?.label || set.system_key} · {set.entries?.length || 0} recompensa(s)</p></div><Badge variant={set.enabled ? "default" : "secondary"}>{set.enabled ? "Habilitado (sem efeito no jogo)" : "Desativado"}</Badge></div>
                    <p className="text-sm text-muted-foreground">{set.description}</p>
                    <div className="flex flex-wrap gap-2"><Button size="sm" variant="outline" onClick={() => editSet(set)}>Editar</Button><Button size="sm" variant="outline" onClick={() => void toggleSet(set)}>{set.enabled ? "Desabilitar" : "Habilitar configuração"}</Button><Button size="sm" variant="destructive" onClick={() => void deleteSet(set.id)}><Trash2 className="mr-1 h-4 w-4" />Excluir</Button></div>
                </div>)}
            </CardContent></Card>
        </div>
    </div>
}
