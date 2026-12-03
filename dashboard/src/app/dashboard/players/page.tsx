"use client"

import { useDeferredValue, useState } from "react"
import { useRouter } from "next/navigation"
import { Eye, RefreshCw, Search, Settings, Mail } from "lucide-react"

import { usePlayers, type PlayerListItem } from "@/hooks/use-players"
import { Avatar, AvatarFallback } from "@/components/ui/avatar"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
    Card,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
} from "@/components/ui/card"
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogHeader,
    DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from "@/components/ui/table"

const defaultPlayerLimit = 500

function formatDateTime(value: string | null): string {
    if (!value) return "-"
    const parsed = new Date(value)
    if (Number.isNaN(parsed.valueOf())) return value
    return new Intl.DateTimeFormat("pt-BR", {
        dateStyle: "short",
        timeStyle: "medium",
    }).format(parsed)
}

function formatSexLabel(sex: number): string {
    return sex === 1 ? "Feminino" : "Masculino"
}

function getPlayerInitials(player: PlayerListItem): string {
    const trimmedName = player.playerName.trim()
    if (!trimmedName) return String(player.id)
    return trimmedName.slice(0, 1).toUpperCase()
}

function DetailField(props: { label: string; value: string }) {
    return (
        <div className="space-y-1 rounded-lg border border-border/60 bg-muted/20 p-3">
            <p className="text-xs uppercase tracking-wide text-muted-foreground">
                {props.label}
            </p>
            <p className="font-medium">{props.value}</p>
        </div>
    )
}

export default function PlayersPage() {
    const router = useRouter()
    const [searchTerm, setSearchTerm] = useState("")
    const deferredSearch = useDeferredValue(searchTerm.trim())
    const [selectedPlayer, setSelectedPlayer] = useState<PlayerListItem | null>(
        null
    )
    const [emailDraft, setEmailDraft] = useState("")
    const [emailSaving, setEmailSaving] = useState(false)
    const [emailMessage, setEmailMessage] = useState<string | null>(null)
    const [emailError, setEmailError] = useState<string | null>(null)

    const { data, isLoading, isFetching, error, refetch } = usePlayers(
        deferredSearch,
        defaultPlayerLimit
    )

    const players = data?.items ?? []
    const totalPlayers = data?.total ?? 0
    const onlinePlayers = data?.onlineCount ?? 0
    const lastRefreshedAt = data?.refreshedAt ?? null

    return (
        <div className="space-y-6">
            <div className="grid gap-4 md:grid-cols-3">
                <Card>
                    <CardHeader className="pb-3">
                        <CardDescription>Online em tempo real</CardDescription>
                        <CardTitle>{onlinePlayers}</CardTitle>
                    </CardHeader>
                </Card>
                <Card>
                    <CardHeader className="pb-3">
                        <CardDescription>Exibindo</CardDescription>
                        <CardTitle>
                            {players.length} / {totalPlayers}
                        </CardTitle>
                    </CardHeader>
                </Card>
                <Card>
                    <CardHeader className="pb-3">
                        <CardDescription>Última atualização</CardDescription>
                        <CardTitle className="text-base">
                            {formatDateTime(lastRefreshedAt)}
                        </CardTitle>
                    </CardHeader>
                </Card>
            </div>

            <Card>
                <CardHeader>
                    <CardTitle>Pesquisar jogadores</CardTitle>
                    <CardDescription>
                        Pesquise por nome, conta, ID ou UID. A lista é atualizada a cada 5 segundos.
                    </CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                    <div className="flex flex-col gap-3 md:flex-row">
                        <div className="relative flex-1">
                            <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
                            <Input
                                placeholder="Digite nome, conta, ID ou UID..."
                                value={searchTerm}
                                onChange={event =>
                                    setSearchTerm(event.target.value)
                                }
                                className="pl-10"
                            />
                        </div>
                        <Button
                            variant="outline"
                            onClick={() => void refetch()}
                            disabled={isLoading || isFetching}
                        >
                            <RefreshCw
                                className={`mr-2 h-4 w-4 ${isFetching ? "animate-spin" : ""}`}
                            />
                            Atualizar
                        </Button>
                    </div>

                    {totalPlayers > players.length ? (
                        <p className="text-sm text-muted-foreground">
                            Exibindo até {players.length} of {totalPlayers}{" "}
                            jogadores mais recentes. Use a pesquisa para filtrar no servidor.
                        </p>
                    ) : null}

                    {error ? (
                        <div className="rounded-lg border border-destructive/40 bg-destructive/10 px-4 py-3 text-sm text-destructive">
                            {error instanceof Error
                                ? error.message
                                : "Falha ao carregar jogadores"}
                        </div>
                    ) : null}
                </CardContent>
            </Card>

            <Card>
                <CardHeader>
                    <CardTitle>Lista de jogadores</CardTitle>
                    <CardDescription>
                        O status online é consultado em tempo real no Redis.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>ID</TableHead>
                                <TableHead>Jogador</TableHead>
                                <TableHead>Conta</TableHead>
                                <TableHead>Nível</TableHead>
                                <TableHead>Servidor</TableHead>
                                <TableHead>Mapa</TableHead>
                                <TableHead>Status</TableHead>
                                <TableHead>Última atividade</TableHead>
                                <TableHead>Ações</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {isLoading ? (
                                <TableRow>
                                    <TableCell
                                        colSpan={9}
                                        className="h-24 text-center text-muted-foreground"
                                    >
                                        Carregando jogadores...
                                    </TableCell>
                                </TableRow>
                            ) : players.length === 0 ? (
                                <TableRow>
                                    <TableCell
                                        colSpan={9}
                                        className="h-24 text-center text-muted-foreground"
                                    >
                                        Nenhum jogador encontrado.
                                    </TableCell>
                                </TableRow>
                            ) : (
                                players.map(player => (
                                    <TableRow key={player.id}>
                                        <TableCell className="font-mono">
                                            {player.id}
                                        </TableCell>
                                        <TableCell>
                                            <div className="flex items-center gap-3">
                                                <Avatar className="h-8 w-8">
                                                    <AvatarFallback>
                                                        {getPlayerInitials(
                                                            player
                                                        )}
                                                    </AvatarFallback>
                                                </Avatar>
                                                <div className="space-y-0.5">
                                                    <p className="font-medium">
                                                        {player.playerName}
                                                    </p>
                                                    <p className="text-xs text-muted-foreground">
                                                        UID {player.playerUid}
                                                    </p>
                                                </div>
                                            </div>
                                        </TableCell>
                                        <TableCell>
                                            {player.accountName}
                                        </TableCell>
                                        <TableCell>
                                            <Badge variant="secondary">
                                                {player.level}
                                            </Badge>
                                        </TableCell>
                                        <TableCell>
                                            {player.serverKey}
                                        </TableCell>
                                        <TableCell>
                                            {player.mapId}
                                            {player.instanceId > 0
                                                ? ` / ${player.instanceId}`
                                                : ""}
                                        </TableCell>
                                        <TableCell>
                                            <Badge
                                                variant={
                                                    player.online
                                                        ? "success"
                                                        : "secondary"
                                                }
                                            >
                                                {player.online
                                                    ? "Online"
                                                    : "Offline"}
                                            </Badge>
                                        </TableCell>
                                        <TableCell className="text-sm">
                                            {formatDateTime(player.lastSeenAt)}
                                        </TableCell>
                                        <TableCell>
                                            <div className="flex items-center gap-1">
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    onClick={() =>
                                                        setSelectedPlayer(player)
                                                        setEmailDraft(player.accountEmail || "")
                                                        setEmailMessage(null)
                                                        setEmailError(null)
                                                    }
                                                >
                                                    <Eye className="mr-1 h-4 w-4" />
                                                    Ver
                                                </Button>
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    onClick={() =>
                                                        router.push(
                                                            `/dashboard/players/${player.id}`
                                                        )
                                                    }
                                                >
                                                    <Settings className="mr-1 h-4 w-4" />
                                                    Gerenciar
                                                </Button>
                                            </div>
                                        </TableCell>
                                    </TableRow>
                                ))
                            )}
                        </TableBody>
                    </Table>
                </CardContent>
            </Card>

            <Dialog
                open={selectedPlayer !== null}
                onOpenChange={open => !open && setSelectedPlayer(null)}
            >
                <DialogContent className="max-w-3xl">
                    <DialogHeader>
                        <DialogTitle>
                            {selectedPlayer?.playerName ?? "Detalhes do jogador"}
                        </DialogTitle>
                        <DialogDescription>
                            ID do jogador {selectedPlayer?.id ?? "-"} | UID{" "}
                            {selectedPlayer?.playerUid ?? "-"}
                        </DialogDescription>
                    </DialogHeader>

                    {selectedPlayer ? (
                        <div className="grid gap-4 md:grid-cols-2">
                            <DetailField
                                label="Conta"
                                value={selectedPlayer.accountName}
                            />
                            <div className="space-y-2 rounded-lg border border-border/60 bg-muted/20 p-3 md:col-span-2">
                                <Label htmlFor="player-account-email">E-mail da conta</Label>
                                <div className="flex flex-col gap-2 sm:flex-row">
                                    <Input id="player-account-email" type="email" value={emailDraft} onChange={event => setEmailDraft(event.target.value)} placeholder="email@exemplo.com" />
                                    <Button disabled={emailSaving || !emailDraft.trim() || emailDraft.trim().toLowerCase() === (selectedPlayer.accountEmail || "").toLowerCase()} onClick={async () => {
                                        setEmailSaving(true)
                                        setEmailMessage(null)
                                        setEmailError(null)
                                        try {
                                            const response = await fetch(`/api/players/${selectedPlayer.id}/email`, { method: "PATCH", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ email: emailDraft }) })
                                            const payload = await response.json()
                                            if (!response.ok) throw new Error(payload.message || "Não foi possível atualizar o e-mail.")
                                            setSelectedPlayer(current => current ? { ...current, accountEmail: payload.email } : current)
                                            setEmailDraft(payload.email)
                                            setEmailMessage("E-mail atualizado com sucesso.")
                                            void refetch()
                                        } catch (error) {
                                            setEmailError(error instanceof Error ? error.message : "Falha ao atualizar e-mail.")
                                        } finally {
                                            setEmailSaving(false)
                                        }
                                    }}>
                                        <Mail className="mr-2 h-4 w-4" />
                                        {emailSaving ? "Salvando..." : "Salvar e-mail"}
                                    </Button>
                                </div>
                                {emailMessage ? <p className="text-sm text-emerald-600">{emailMessage}</p> : null}
                                {emailError ? <p className="text-sm text-destructive">{emailError}</p> : null}
                                <p className="text-xs text-muted-foreground">Somente ADM pode alterar o e-mail da conta do jogo.</p>
                            </div>
                            <DetailField
                                label="Servidor"
                                value={`${selectedPlayer.serverKey} (#${selectedPlayer.serverId})`}
                            />
                            <DetailField
                                label="Nível"
                                value={String(selectedPlayer.level)}
                            />
                            <DetailField
                                label="Sexo"
                                value={formatSexLabel(selectedPlayer.sex)}
                            />
                            <DetailField
                                label="Mapa / Instância"
                                value={`${selectedPlayer.mapId} / ${selectedPlayer.instanceId}`}
                            />
                            <DetailField
                                label="Posição"
                                value={`${selectedPlayer.position.x}, ${selectedPlayer.position.y}`}
                            />
                            <DetailField
                                label="Online"
                                value={
                                    selectedPlayer.online ? "Online" : "Offline"
                                }
                            />
                            <DetailField
                                label="Última atividade"
                                value={formatDateTime(
                                    selectedPlayer.lastSeenAt
                                )}
                            />
                            <DetailField
                                label="Último login"
                                value={formatDateTime(
                                    selectedPlayer.lastLoginAt
                                )}
                            />
                            <DetailField
                                label="Último movimento"
                                value={formatDateTime(
                                    selectedPlayer.lastMoveAt
                                )}
                            />
                            <DetailField
                                label="Atualizado em"
                                value={formatDateTime(selectedPlayer.updatedAt)}
                            />
                            <DetailField
                                label="Criado em"
                                value={formatDateTime(selectedPlayer.createdAt)}
                            />
                        </div>
                    ) : null}
                </DialogContent>
            </Dialog>
        </div>
    )
}
