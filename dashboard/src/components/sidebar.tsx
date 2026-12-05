"use client"

import { useState } from "react"
import Link from "next/link"
import { usePathname } from "next/navigation"
import {
    CalendarCheck,
    CalendarDays,
    ChevronLeft,
    ChevronRight,
    Gift,
    MapPin,
    Network,
    Package,
    PackageOpen,
    Settings,
    Shield,
    Swords,
    Users,
    UserCog,
} from "lucide-react"

import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"

type NavItem = {
    title: string
    href: string
    icon: typeof Shield
    children?: NavItem[]
}

const navItems: NavItem[] = [
    {
        title: "Linhas",
        href: "/dashboard",
        icon: Network,
        children: [
            {
                title: "Configurações do jogo",
                href: "/dashboard/game-config",
                icon: Settings,
            },
        ],
    },
    {
        title: "Gerenciamento da equipe",
        href: "/dashboard/staff",
        icon: UserCog,
    },
    {
        title: "Gerenciamento de jogadores",
        href: "/dashboard/players",
        icon: Users,
    },
    {
        title: "Códigos de presente",
        href: "/dashboard/gift-codes",
        icon: Gift,
    },
    {
        title: "Presentes especiais",
        href: "/dashboard/special-gifts",
        icon: Gift,
    },
    {
        title: "Gerenciamento de itens",
        href: "/dashboard/items",
        icon: Package,
    },
    {
        title: "Caixas e sacolas",
        href: "/dashboard/box-items",
        icon: PackageOpen,
    },
    {
        title: "Tabelas de recompensas",
        href: "/dashboard/loot",
        icon: Swords,
    },
    {
        title: "Recompensas de chefes",
        href: "/dashboard/boss-loot",
        icon: Swords,
    },
    {
        title: "Atividades",
        href: "/dashboard/activities",
        icon: CalendarDays,
    },
    {
        title: "Recompensas de login diário",
        href: "/dashboard/daily-signin-rewards",
        icon: CalendarCheck,
    },
    {
        title: "Itens de cenário",
        href: "/dashboard/scene-items",
        icon: MapPin,
    },
]

function isActiveNavItem(pathname: string, href: string): boolean {
    return (
        pathname === href ||
        (href !== "/dashboard" && pathname.startsWith(`${href}/`))
    )
}

type SidebarProps = {
    adminUser: string
    isADM: boolean
    canReadPlayers: boolean
}

export function Sidebar({ adminUser, isADM, canReadPlayers }: SidebarProps) {
    const pathname = usePathname()
    const [collapsed, setCollapsed] = useState(false)

    return (
        <div
            className={cn(
                "flex flex-col border-r bg-card transition-all duration-300",
                collapsed ? "w-16" : "w-64"
            )}
        >
            <div className="flex h-16 items-center justify-between border-b px-4">
                {!collapsed ? (
                    <div className="flex items-center gap-2">
                        <Shield className="h-6 w-6 text-primary" />
                        <span className="text-lg font-bold">ADM Sirius</span>
                    </div>
                ) : null}
                <Button
                    variant="ghost"
                    size="icon"
                    onClick={() => setCollapsed(current => !current)}
                    className="h-8 w-8"
                >
                    {collapsed ? (
                        <ChevronRight className="h-4 w-4" />
                    ) : (
                        <ChevronLeft className="h-4 w-4" />
                    )}
                </Button>
            </div>

            <nav className="flex-1 space-y-1 p-2">
                {navItems.filter(item => (!["/dashboard/staff", "/dashboard/special-gifts"].includes(item.href) || isADM) && (item.href !== "/dashboard/players" || canReadPlayers)).map(item => (
                    <NavEntry
                        key={item.href}
                        item={item}
                        pathname={pathname}
                        collapsed={collapsed}
                        depth={0}
                    />
                ))}
            </nav>

            <div className="border-t p-4">
                {!collapsed ? (
                    <div className="text-xs text-muted-foreground">
                        <p>Conectado como:</p>
                        <p className="font-medium text-foreground">
                            {adminUser}
                        </p>
                    </div>
                ) : null}
            </div>
        </div>
    )
}

type NavEntryProps = {
    item: NavItem
    pathname: string
    collapsed: boolean
    depth: number
}

function NavEntry({ item, pathname, collapsed, depth }: NavEntryProps) {
    const Icon = item.icon
    const isActive = isActiveNavItem(pathname, item.href)

    return (
        <>
            <Link
                href={item.href}
                className={cn(
                    "flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition-colors",
                    isActive
                        ? "bg-primary text-primary-foreground"
                        : "text-muted-foreground hover:bg-accent hover:text-accent-foreground",
                    collapsed && "justify-center",
                    !collapsed && depth > 0 && "ml-4"
                )}
            >
                <Icon className="h-5 w-5 shrink-0" />
                {!collapsed ? <span>{item.title}</span> : null}
            </Link>
            {!collapsed && item.children
                ? item.children.map(child => (
                      <NavEntry
                          key={child.href}
                          item={child}
                          pathname={pathname}
                          collapsed={collapsed}
                          depth={depth + 1}
                      />
                  ))
                : null}
        </>
    )
}
