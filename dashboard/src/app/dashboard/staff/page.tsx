"use client"

import { useCallback, useEffect, useState } from "react"
import { toast } from "sonner"
import { Shield, ShieldCheck, UserPlus, UserRoundX, RefreshCw } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Switch } from "@/components/ui/switch"
import { Label } from "@/components/ui/label"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"

type StaffMember = {
    accountId: string
    username: string
    email: string | null
    role: "staff"
    permissions: string[]
    updatedAt: string
}
const permissionLabels: Record<string, string> = {
    "players.read": "Consultar jogadores",
    "players.ban": "Banir contas",
    "players.unban": "Remover banimento",
    "tickets.read": "Consultar tickets",
    "tickets.reply": "Responder tickets",
}

export default function StaffManagementPage() {
    const [items, setItems] = useState<StaffMember[]>([])
    const [username, setUsername] = useState("")
    const [editingUsername, setEditingUsername] = useState<string | null>(null)
    const [permissions, setPermissions] = useState<string[]>(["players.read", "tickets.read", "tickets.reply"])
    const [loading, setLoading] = useState(true)
    const [saving, setSaving] = useState(false)

    const refresh = useCallback(async () => {
        setLoading(true)
        try {
            const response = await fetch("/api/staff/roles", { cache: "no-store" })
            const payload = await response.json()
            if (!response.ok) throw new Error(payload.message || "Falha ao carregar equipe.")
            setItems(payload.items || [])
        } catch (error) {
            toast.error(error instanceof Error ? error.message : "Falha ao carregar equipe.")
        } finally {
            setLoading(false)
        }
    }, [])

    useEffect(() => { void refresh() }, [refresh])

    function togglePermission(permission: string, checked: boolean) {
        setPermissions(current => checked ? [...current, permission] : current.filter(value => value !== permission))
    }

    async function save(role: "staff" | "none", targetUsername = username, nextPermissions = permissions) {
        if (!targetUsername.trim()) {
            toast.error("Informe o usuário da conta existente.")
            return
        }
        setSaving(true)
        try {
            const response = await fetch("/api/staff/roles", {
                method: "PUT",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ username: targetUsername, role, permissions: nextPermissions }),
            })
            const payload = await response.json()
            if (!response.ok) throw new Error(payload.message || "Falha ao salvar.")
            toast.success(payload.message)
            setUsername("")
            setEditingUsername(null)
            await refresh()
        } catch (error) {
            toast.error(error instanceof Error ? error.message : "Falha ao salvar.")
        } finally {
            setSaving(false)
        }
    }

    return (
        <div className="mx-auto max-w-6xl space-y-6">
            <div>
                <div className="flex items-center gap-2">
                    <ShieldCheck className="h-7 w-7 text-primary" />
                    <h1 className="text-2xl font-bold">Equipe do Sirius</h1>
                    <Badge>ADM</Badge>
                </div>
                <p className="mt-2 text-sm text-muted-foreground">Gerencie membros Staff e suas permissões. Somente ADM pode acessar esta área.</p>
            </div>

            <Card>
                <CardHeader>
                    <CardTitle className="flex items-center gap-2"><UserPlus className="h-5 w-5" /> {editingUsername ? "Editar permissões: " + editingUsername : "Conceder cargo Staff"}</CardTitle>
                    <CardDescription>Informe uma conta cadastrada ou selecione um membro para editar permissões.</CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                    <div className="grid gap-3 md:grid-cols-[1fr_auto]">
                        <Input value={username} onChange={event => setUsername(event.target.value)} placeholder="Nome de usuário da conta" />
                        <Button disabled={saving || !username.trim()} onClick={() => void save("staff")}><UserPlus className="mr-2 h-4 w-4" /> {editingUsername ? "Salvar permissões" : "Conceder Staff"}</Button>
                    </div>
                    <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                        {Object.entries(permissionLabels).map(([key, label]) => (
                            <div key={key} className="flex items-center gap-2 rounded-lg border p-3">
                                <Switch id={key} checked={permissions.includes(key)} onCheckedChange={(checked: boolean) => togglePermission(key, checked)} />
                                <Label htmlFor={key}>{label}</Label>
                            </div>
                        ))}
                    </div>
                </CardContent>
            </Card>

            <Card>
                <CardHeader className="flex flex-row items-center justify-between">
                    <div><CardTitle>Membros Staff ({items.length})</CardTitle><CardDescription>As alterações são registradas no histórico administrativo.</CardDescription></div>
                    <Button variant="outline" size="sm" onClick={() => void refresh()} disabled={loading}><RefreshCw className="mr-2 h-4 w-4" /> Atualizar</Button>
                </CardHeader>
                <CardContent>
                    <Table>
                        <TableHeader><TableRow><TableHead>Conta</TableHead><TableHead>E-mail</TableHead><TableHead>Permissões</TableHead><TableHead>Gerenciar</TableHead></TableRow></TableHeader>
                        <TableBody>
                            {loading ? <TableRow><TableCell colSpan={4}>Carregando...</TableCell></TableRow> :
                            items.length === 0 ? <TableRow><TableCell colSpan={4} className="text-center text-muted-foreground">Nenhum membro Staff cadastrado.</TableCell></TableRow> :
                            items.map(item => <TableRow key={item.accountId}>
                                <TableCell className="font-medium"><Shield className="mr-2 inline h-4 w-4" />{item.username}</TableCell>
                                <TableCell>{item.email || "—"}</TableCell>
                                <TableCell><div className="flex flex-wrap gap-1">{item.permissions.map(permission => <Badge key={permission} variant="secondary">{permissionLabels[permission] || permission}</Badge>)}</div></TableCell>
                                <TableCell><div className="flex flex-wrap gap-2"><Button size="sm" variant="outline" disabled={saving} onClick={() => { setUsername(item.username); setPermissions(item.permissions); setEditingUsername(item.username) }}>Editar permissões</Button><Button size="sm" variant="destructive" disabled={saving} onClick={() => void save("none", item.username, [])}><UserRoundX className="mr-2 h-4 w-4" /> Remover cargo</Button></div></TableCell>
                            </TableRow>)}
                        </TableBody>
                    </Table>
                </CardContent>
            </Card>
        </div>
    )
}
