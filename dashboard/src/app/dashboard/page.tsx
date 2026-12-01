"use client"

import Link from "next/link"
import { useCallback, useEffect, useState } from "react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Switch } from "@/components/ui/switch"
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from "@/components/ui/table"
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancelar,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
} from "@/components/ui/alert-dialog"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import {
    gatewayConfigService,
    type GatewayLine,
} from "@/services/gateway-config.service"
import { gameConfigService } from "@/services/game-config.service"

const STATUS_COLORS: Record<GatewayLine["status"], "default" | "secondary" | "destructive"> = {
    online: "default",
    maintenance: "secondary",
    offline: "destructive",
}

const MAINTENANCE_KEY = "maintenance_mode"

export default function DashboardPage() {
    const [lines, setLines] = useState<GatewayLine[]>([])
    const [loading, setLoading] = useState(true)
    const [deleteTarget, setExcluirTarget] = useState<GatewayLine | null>(null)
    const [maintenance, setMaintenance] = useState<boolean | null>(null)
    const [pendingMaintenance, setPendingMaintenance] = useState<boolean | null>(null)
    const [maintenanceBusy, setMaintenanceBusy] = useState(false)

    const refresh = useCallback(async () => {
        setLoading(true)
        try {
            const [linesData, serverSettings] = await Promise.all([
                gatewayConfigService.list(),
                gameConfigService.list("server"),
            ])
            setLines(linesData)
            const entry = serverSettings.find(item => item.key === MAINTENANCE_KEY)
            setMaintenance(Boolean(entry?.value))
        } catch (error) {
            toast.error(error instanceof Error ? error.message : "Falha ao carregar o painel")
        } finally {
            setLoading(false)
        }
    }, [])

    useEffect(() => {
        void refresh()
    }, [refresh])

    async function handleStatusChange(line: GatewayLine, next: GatewayLine["status"]) {
        try {
            const updated = await gatewayConfigService.update(line.id, { status: next })
            setLines(prev => prev.map(l => (l.id === updated.id ? updated : l)))
            toast.success(`Linha ${line.id} definida como ${next === "online" ? "online" : next === "maintenance" ? "em manutenção" : "offline"}`)
        } catch (error) {
            toast.error(error instanceof Error ? error.message : "Falha ao atualizar o status")
        }
    }

    async function handleExcluir() {
        if (!deleteTarget) return
        try {
            await gatewayConfigService.remove(deleteTarget.id)
            setLines(prev => prev.filter(l => l.id !== deleteTarget.id))
            toast.success(`Linha ${deleteTarget.id} excluída`)
        } catch (error) {
            toast.error(error instanceof Error ? error.message : "Falha ao excluir")
        } finally {
            setExcluirTarget(null)
        }
    }

    async function commitMaintenance() {
        if (pendingMaintenance === null) return
        const next = pendingMaintenance
        setMaintenanceBusy(true)
        try {
            const item = await gameConfigService.upsert("server", {
                key: MAINTENANCE_KEY,
                value: next,
            })
            setMaintenance(Boolean(item.value))
            toast.success(
                next
                    ? "Manutenção ativada — todos os jogadores conectados serão desconectados"
                    : "Manutenção desativada — os logins foram liberados",
            )
        } catch (error) {
            toast.error(error instanceof Error ? error.message : "Falha ao atualizar o modo de manutenção")
        } finally {
            setMaintenanceBusy(false)
            setPendingMaintenance(null)
        }
    }

    return (
        <div className="space-y-6 p-6">
            <div className="flex items-center justify-between">
                <div>
                    <h1 className="text-2xl font-bold">Linhas de acesso</h1>
                    <p className="text-sm text-muted-foreground">
                        Configuração em tempo real das linhas disponibilizadas pelo getLineInfo. As alterações são aplicadas em menos de 1 segundo.
                        Ao colocar uma linha offline ou em manutenção, todos os jogadores conectados nela são desconectados.
                    </p>
                </div>
                <Button asChild>
                    <Link href="/dashboard/lines/new">Nova linha</Link>
                </Button>
            </div>

            <Card>
                <CardHeader>
                    <CardTitle>Manutenção global</CardTitle>
                </CardHeader>
                <CardContent>
                    <div className="flex items-center justify-between gap-4">
                        <div className="space-y-1">
                            <p className="text-sm font-medium">
                                Modo de manutenção
                                {maintenance === true ? (
                                    <Badge variant="destructive" className="ml-2">ativada</Badge>
                                ) : maintenance === false ? (
                                    <Badge variant="secondary" className="ml-2">desativada</Badge>
                                ) : null}
                            </p>
                            <p className="text-sm text-muted-foreground">
                                Quando ativado, todos os logins são bloqueados e os jogadores conectados são desconectados.
                            </p>
                        </div>
                        <Switch
                            checked={Boolean(maintenance)}
                            disabled={maintenance === null || maintenanceBusy}
                            onCheckedChange={value => setPendingMaintenance(value)}
                        />
                    </div>
                </CardContent>
            </Card>

            <Card>
                <CardHeader>
                    <CardTitle>Linhas configuradas ({lines.length})</CardTitle>
                </CardHeader>
                <CardContent>
                    {loading ? (
                        <p className="text-sm text-muted-foreground">Carregando…</p>
                    ) : lines.length === 0 ? (
                        <p className="text-sm text-muted-foreground">
                            Nenhuma linha cadastrada. Crie uma linha para disponibilizar canais ao cliente Flash.
                        </p>
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>ID</TableHead>
                                    <TableHead>Nome</TableHead>
                                    <TableHead>URL</TableHead>
                                    <TableHead className="text-right">Máximo</TableHead>
                                    <TableHead>Leilão</TableHead>
                                    <TableHead>Guilda</TableHead>
                                    <TableHead>Status</TableHead>
                                    <TableHead className="text-right">Ações</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {lines.map(line => (
                                    <TableRow key={line.id}>
                                        <TableCell>{line.id}</TableCell>
                                        <TableCell className="font-medium">{line.name}</TableCell>
                                        <TableCell className="font-mono text-xs">{line.url}</TableCell>
                                        <TableCell className="text-right">{line.max_clients}</TableCell>
                                        <TableCell>
                                            <Badge variant={line.auction ? "default" : "outline"}>
                                                {line.auction ? "Sim" : "Não"}
                                            </Badge>
                                        </TableCell>
                                        <TableCell>
                                            <Badge variant={line.guild ? "default" : "outline"}>
                                                {line.guild ? "Sim" : "Não"}
                                            </Badge>
                                        </TableCell>
                                        <TableCell>
                                            <Select
                                                value={line.status}
                                                onValueChange={value =>
                                                    handleStatusChange(line, value as GatewayLine["status"])
                                                }
                                            >
                                                <SelectTrigger className="w-[140px]">
                                                    <SelectValue>
                                                        <Badge variant={STATUS_COLORS[line.status]}>
                                                            {line.status}
                                                        </Badge>
                                                    </SelectValue>
                                                </SelectTrigger>
                                                <SelectContent>
                                                    <SelectItem value="online">online</SelectItem>
                                                    <SelectItem value="maintenance">Em manutenção</SelectItem>
                                                    <SelectItem value="offline">offline</SelectItem>
                                                </SelectContent>
                                            </Select>
                                        </TableCell>
                                        <TableCell className="text-right space-x-2">
                                            <Button variant="outline" size="sm" asChild>
                                                <Link href={`/dashboard/lines/${line.id}`}>Editar</Link>
                                            </Button>
                                            <Button
                                                variant="destructive"
                                                size="sm"
                                                onClick={() => setExcluirTarget(line)}
                                            >
                                                Excluir
                                            </Button>
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    )}
                </CardContent>
            </Card>

            <AlertDialog open={deleteTarget !== null} onOpenChange={open => !open && setExcluirTarget(null)}>
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>Excluir a linha {deleteTarget?.id}?</AlertDialogTitle>
                        <AlertDialogDescription>
                            O cliente Flash deixará de exibir esta linha em aproximadamente 1 segundo. Os jogadores já conectados
                            não serão desconectados. Esta ação é irreversível.
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancelar>Cancelarar</AlertDialogCancelar>
                        <AlertDialogAction onClick={handleExcluir}>Excluir</AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>

            <AlertDialog
                open={pendingMaintenance !== null}
                onOpenChange={open => !open && !maintenanceBusy && setPendingMaintenance(null)}
            >
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>
                            {pendingMaintenance
                                ? "Ativar o modo de manutenção?"
                                : "Desativar o modo de manutenção?"}
                        </AlertDialogTitle>
                        <AlertDialogDescription>
                            {pendingMaintenance
                                ? "Todos os jogadores conectados serão desconectados em aproximadamente 1 segundo. Novos logins serão recusados com uma mensagem de servidor indisponível até a manutenção ser desativada."
                                : "Os logins serão liberados imediatamente. Os jogadores que já estiverem conectados não serão afetados."}
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancelar disabled={maintenanceBusy}>Cancelarar</AlertDialogCancelar>
                        <AlertDialogAction onClick={commitMaintenance} disabled={maintenanceBusy}>
                            {maintenanceBusy ? "Aplicando…" : "Confirmarar"}
                        </AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
        </div>
    )
}
