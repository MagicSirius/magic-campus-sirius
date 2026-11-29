import { Sidebar } from "@/components/sidebar"
import { Header } from "@/components/header"
import { DEFAULT_ADMIN_USER } from "@/lib/admin-auth"
import { createClient } from "@/lib/supabase/server"
import { createAdminClient } from "@/lib/supabase/admin"

async function getDashboardIdentity() {
    const supabase = await createClient()
    const { data: { user }, error } = await supabase.auth.getUser()
    if (error || !user?.email) {
        return { displayName: DEFAULT_ADMIN_USER, isADM: false, canReadPlayers: false }
    }

    const db = createAdminClient()
    const { data: account } = await db
        .from("accounts")
        .select("id, username")
        .ilike("email", user.email)
        .maybeSingle()

    if (!account) {
        return { displayName: user.email, isADM: false, canReadPlayers: false }
    }

    const { data: role } = await db
        .from("account_staff_roles")
        .select("role, permissions")
        .eq("account_id", account.id)
        .maybeSingle()

    return {
        displayName: account.username,
        isADM: role?.role === "adm",
        canReadPlayers: role?.role === "adm" || (role?.role === "staff" && Array.isArray(role.permissions) && role.permissions.includes("players.read")),
    }
}

export default async function DashboardLayout({
    children,
}: {
    children: React.ReactNode
}) {
    const identity = await getDashboardIdentity()

    return (
        <div className="flex h-screen overflow-hidden">
            <Sidebar adminUser={identity.displayName} isADM={identity.isADM} canReadPlayers={identity.canReadPlayers} />
            <div className="flex flex-1 flex-col overflow-hidden">
                <Header adminUser={identity.displayName} />
                <main className="flex-1 overflow-y-auto bg-muted/40 p-6">
                    {children}
                </main>
            </div>
        </div>
    )
}