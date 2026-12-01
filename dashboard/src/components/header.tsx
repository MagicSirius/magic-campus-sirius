"use client"

import { startTransition, useState } from "react"
import { Bell, Search, User } from "lucide-react"
import { usePathname, useRouter } from "next/navigation"

import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Input } from "@/components/ui/input"
import { ThemeToggle } from "@/components/theme-toggle"
import { createClient } from "@/lib/supabase/client"
import { APP_ROUTES } from "@/lib/routes"

const PAGE_HEADER_META: Record<string, { title: string; description: string }> =
    {
        "/dashboard": {
            title: "Painel de controle",
            description: "Visão geral das estatísticas do servidor",
        },
        "/dashboard/players": {
            title: "Gerenciamento de jogadores",
            description: "Pesquise e consulte informações dos jogadores",
        },
        "/dashboard/items": {
            title: "Gerenciamento de itens",
            description: "Consulte todos os itens do jogo",
        },
        "/dashboard/box-items": {
            title: "Gerenciamento de caixas e sacolas",
            description:
                "Consulte itens utilizáveis e configure suas recompensas",
        },
        "/dashboard/economy": {
            title: "Gerenciamento da economia",
            description:
                "Monitore transações, lojas e alertas da economia",
        },
        "/dashboard/events": {
            title: "Gerenciamento de eventos",
            description: "Configure e gerencie eventos do jogo",
        },
        "/dashboard/gift-codes": {
            title: "Gerenciamento de códigos de presente",
            description: "Crie e gerencie códigos de presente",
        },
        "/dashboard/server": {
            title: "Gerenciamento do servidor",
            description: "Monitore e gerencie o servidor",
        },
        "/dashboard/actions": {
            title: "Ações de GM",
            description: "Execute ações administrativas nos jogadores",
        },
        "/dashboard/map-viewer": {
            title: "Visualizador de mapas",
            description:
                "Inspecione os mapas e suas coordenadas",
        },
    }

function resolvePageMeta(pathname: string) {
    if (pathname.startsWith("/dashboard/box-items/")) {
        return {
            title: "Recompensas de caixas e sacolas",
            description:
                "Edite as recompensas do item selecionado",
        }
    }
    if (pathname === "/dashboard/boss-loot") {
        return {
            title: "Recompensas de chefes",
            description:
                "Configure horários e recompensas diárias de chefes: itens, moedas e experiência",
        }
    }
    if (pathname.startsWith("/dashboard/boss-loot/")) {
        return {
            title: "Editor de recompensas de chefes",
            description:
                "Ajuste chances, quantidades, filtros e tipos de recompensa",
        }
    }

    return (
        PAGE_HEADER_META[pathname] ?? {
            title: "Painel administrativo",
            description: "Administração e operações do jogo",
        }
    )
}

type HeaderProps = {
    adminUser: string
}

export function Header({ adminUser }: HeaderProps) {
    const pathname = usePathname()
    const router = useRouter()
    const [isLoggingOut, setIsLoggingOut] = useState(false)
    const pageMeta = resolvePageMeta(pathname)

    async function handleLogout() {
        setIsLoggingOut(true)

        try {
            const supabase = createClient()
            await supabase.auth.signOut()
        } finally {
            startTransition(() => {
                router.replace(APP_ROUTES.login)
                router.refresh()
            })
            setIsLoggingOut(false)
        }
    }

    return (
        <header className="sticky top-0 z-10 border-b bg-background px-6 py-3">
            <div className="flex items-center gap-4">
                <div className="flex min-w-0 flex-1 items-center gap-4">
                    <div className="min-w-0 flex-1">
                        <h1 className="truncate text-lg font-semibold leading-6">
                            {pageMeta.title}
                        </h1>
                        <p className="truncate text-sm text-muted-foreground">
                            {pageMeta.description}
                        </p>
                    </div>

                    <div className="relative hidden w-full max-w-md lg:block">
                        <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
                        <Input
                            type="search"
                            placeholder="Pesquisar jogadores, itens, transações..."
                            className="pl-10"
                        />
                    </div>
                </div>

                <div className="flex shrink-0 items-center gap-4">
                    <ThemeToggle />

                    <DropdownMenu>
                        <DropdownMenuTrigger asChild>
                            <Button
                                variant="ghost"
                                size="icon"
                                className="relative"
                            >
                                <Bell className="h-5 w-5" />
                                <Badge className="absolute -right-1 -top-1 flex h-5 w-5 items-center justify-center rounded-full p-0 text-xs">
                                    3
                                </Badge>
                            </Button>
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end" className="w-80">
                            <DropdownMenuLabel>Notificações</DropdownMenuLabel>
                            <DropdownMenuSeparator />
                            <div className="max-h-96 overflow-y-auto">
                                <DropdownMenuItem className="flex flex-col items-start gap-1">
                                    <div className="flex items-center gap-2">
                                        <Badge variant="warning">Aviso</Badge>
                                        <span className="text-xs text-muted-foreground">
                                            Há 2 min
                                        </span>
                                    </div>
                                    <p className="text-sm">
                                        Transação suspeita detectada do jogador xXGamerXx
                                    </p>
                                </DropdownMenuItem>
                                <DropdownMenuItem className="flex flex-col items-start gap-1">
                                    <div className="flex items-center gap-2">
                                        <Badge variant="success">Sucesso</Badge>
                                        <span className="text-xs text-muted-foreground">
                                            Há 15 min
                                        </span>
                                    </div>
                                    <p className="text-sm">
                                        Manutenção do servidor concluída
                                    </p>
                                </DropdownMenuItem>
                                <DropdownMenuItem className="flex flex-col items-start gap-1">
                                    <div className="flex items-center gap-2">
                                        <Badge variant="destructive">
                                            Alerta
                                        </Badge>
                                        <span className="text-xs text-muted-foreground">
                                            Há 1 hora
                                        </span>
                                    </div>
                                    <p className="text-sm">
                                        Uso de CPU do servidor 2 acima de 90%
                                    </p>
                                </DropdownMenuItem>
                            </div>
                        </DropdownMenuContent>
                    </DropdownMenu>

                    <DropdownMenu>
                        <DropdownMenuTrigger asChild>
                            <Button
                                variant="ghost"
                                className="relative h-9 w-9 rounded-full"
                            >
                                <Avatar className="h-9 w-9">
                                    <AvatarImage
                                        src="/avatar.png"
                                        alt={adminUser}
                                    />
                                    <AvatarFallback>
                                        <User className="h-5 w-5" />
                                    </AvatarFallback>
                                </Avatar>
                            </Button>
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end" className="w-56">
                            <DropdownMenuLabel>Minha conta</DropdownMenuLabel>
                            <DropdownMenuSeparator />
                            <DropdownMenuItem disabled>
                                <User className="mr-2 h-4 w-4" />
                                <span>{adminUser}</span>
                            </DropdownMenuItem>
                            <DropdownMenuItem disabled>
                                <Bell className="mr-2 h-4 w-4" />
                                <span>Sessão administrativa ativa</span>
                            </DropdownMenuItem>
                            <DropdownMenuSeparator />
                            <DropdownMenuItem
                                disabled={isLoggingOut}
                                onClick={() => void handleLogout()}
                            >
                                <span>
                                    {isLoggingOut
                                        ? "Saindo..."
                                        : "Sair"}
                                </span>
                            </DropdownMenuItem>
                        </DropdownMenuContent>
                    </DropdownMenu>
                </div>
            </div>
        </header>
    )
}
