import { createClient } from "@/lib/supabase/server"
import { createAdminClient } from "@/lib/supabase/admin"
import {
    type AdminSession,
    getAdminSecret,
    getAdminDisplayName,
    isAdminUser,
} from "@/lib/admin-auth"

export type DashboardRole = "adm" | "staff"
export type DashboardPermission =
    | "players.read"
    | "players.ban"
    | "players.unban"
    | "tickets.read"
    | "tickets.reply"

export type DashboardSession = AdminSession & {
    accountId: string
    role: DashboardRole
    permissions: DashboardPermission[]
}

async function buildDashboardSession(): Promise<DashboardSession | null> {
    const secret = getAdminSecret()
    if (!secret) return null

    try {
        const auth = await createClient()
        const { data: { user }, error } = await auth.auth.getUser()
        if (error || !user?.email) return null

        const db = createAdminClient()
        const { data: account, error: accountError } = await db
            .from("accounts")
            .select("id, username")
            .ilike("email", user.email)
            .maybeSingle()

        if (accountError || !account) return null

        const { data: roleRow, error: roleError } = await db
            .from("account_staff_roles")
            .select("role, permissions")
            .eq("account_id", account.id)
            .maybeSingle()

        if (roleError || !roleRow) return null

        if (roleRow.role === "adm") {
            if (!isAdminUser(user)) return null
            return {
                secret,
                user: getAdminDisplayName(account.username || user.email),
                accountId: account.id,
                role: "adm",
                permissions: [],
            }
        }

        if (roleRow.role !== "staff") return null
        const permissions = Array.isArray(roleRow.permissions)
            ? roleRow.permissions.filter((value): value is DashboardPermission =>
                ["players.read", "players.ban", "players.unban", "tickets.read", "tickets.reply"].includes(value)
            )
            : []

        return {
            secret,
            user: getAdminDisplayName(account.username || user.email),
            accountId: account.id,
            role: "staff",
            permissions,
        }
    } catch {
        return null
    }
}

export async function readDashboardSession(
    requiredPermission?: DashboardPermission
): Promise<DashboardSession | null> {
    const session = await buildDashboardSession()
    if (!session) return null
    if (session.role === "adm") return session
    if (!requiredPermission || !session.permissions.includes(requiredPermission)) return null
    return session
}

/** Legacy admin endpoints remain ADM-only until individually migrated. */
export async function readAdminSessionFromCookies(): Promise<AdminSession | null> {
    const session = await buildDashboardSession()
    return session?.role === "adm" ? session : null
}

export async function readAdminSessionFromRequest(
    _request?: unknown
): Promise<AdminSession | null> {
    const session = await buildDashboardSession()
    return session?.role === "adm" ? session : null
}
