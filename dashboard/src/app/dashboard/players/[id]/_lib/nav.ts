import {
    Backpack,
    Boxes,
    Coins,
    Leaf,
    PawPrint,
    Package,
    Shield,
    Sparkles,
    Swords,
    Target,
    User,
    UsersRound,
    type LucideIcon,
} from "lucide-react"

type PlayerNavCategory =
    | "Principal"
    | "Combate"
    | "Economia"
    | "Inventário"
    | "Personalização"
    | "Sistemas"
    | "Social"

export type PlayerNavItem = {
    value: string
    label: string
    icon: LucideIcon
    category: PlayerNavCategory
}

export const PLAYER_NAV_ITEMS: PlayerNavItem[] = [
    { value: "overview", label: "Visão geral", icon: User, category: "Principal" },
    {
        value: "progression",
        label: "Progressão",
        icon: Sparkles,
        category: "Principal",
    },
    {
        value: "attributes",
        label: "Atributos",
        icon: Target,
        category: "Principal",
    },
    {
        value: "combat",
        label: "Atributos de combate",
        icon: Swords,
        category: "Combate",
    },
    { value: "wallet", label: "Carteira", icon: Coins, category: "Economia" },
    {
        value: "resources",
        label: "Recursos",
        icon: Backpack,
        category: "Economia",
    },
    {
        value: "items",
        label: "Itens",
        icon: Package,
        category: "Inventário",
    },
    {
        value: "pets",
        label: "Mascotes",
        icon: PawPrint,
        category: "Inventário",
    },
    {
        value: "dress-panel",
        label: "Vestuário",
        icon: Sparkles,
        category: "Personalização",
    },
    {
        value: "life-skills",
        label: "Habilidades de vida",
        icon: Leaf,
        category: "Personalização",
    },
    { value: "gm", label: "GM", icon: Shield, category: "Sistemas" },
    {
        value: "feature-state",
        label: "Sistemas do jogo",
        icon: Boxes,
        category: "Sistemas",
    },
    {
        value: "relationships",
        label: "Relacionamentos",
        icon: UsersRound,
        category: "Social",
    },
]

export const PLAYER_NAV_CATEGORIES: PlayerNavCategory[] = [
    ...new Set(PLAYER_NAV_ITEMS.map(item => item.category)),
]
