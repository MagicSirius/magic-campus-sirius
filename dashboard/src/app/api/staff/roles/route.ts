import { NextRequest, NextResponse } from "next/server"

import { isAdminUser } from "@/lib/admin-auth"
import { createClient } from "@/lib/supabase/server"
import { createAdminClient } from "@/lib/supabase/admin"

export const dynamic = "force-dynamic"

const allowedPermissions = new Set([
    "players.read",
    "players.ban",
    "players.unban",
    "tickets.read",
    "tickets.reply",
])

async function getADMContext() {
    const auth = await createClient()
    const { data: { user }, error } = await auth.auth.getUser()
    if (error || !user?.email || !isAdminUser(user)) {
        return { response: NextResponse.json({ ok: false, message: "Acesso não autorizado." }, { status: 403 }) }
    }

    const db = createAdminClient()
    const { data: account, error: accountError } = await db
        .from("accounts")
        .select("id, username")
        .ilike("email", user.email)
        .maybeSingle()

    if (accountError || !account) {
        return { response: NextResponse.json({ ok: false, message: "Conta de jogo vinculada ao e-mail não encontrada." }, { status: 404 }) }
    }

    const { data: role, error: roleError } = await db
        .from("account_staff_roles")
        .select("role")
        .eq("account_id", account.id)
        .maybeSingle()

    if (roleError || role?.role !== "adm") {
        return { response: NextResponse.json({ ok: false, message: "Somente ADM pode gerenciar a equipe." }, { status: 403 }) }
    }

    return { db, actor: account }
}

export async function GET() {
    const context = await getADMContext()
    if ("response" in context) return context.response

    const { data, error } = await context.db
        .from("account_staff_roles")
        .select("account_id, role, permissions, updated_at, accounts!inner(username,email)")
        .eq("role", "staff")
        .order("updated_at", { ascending: false })

    if (error) return NextResponse.json({ ok: false, message: "Não foi possível carregar a equipe." }, { status: 500 })

    return NextResponse.json({
        ok: true,
        items: (data || []).map((row: any) => ({
            accountId: row.account_id,
            username: row.accounts.username,
            email: row.accounts.email,
            role: row.role,
            permissions: row.permissions || [],
            updatedAt: row.updated_at,
        })),
        permissionCatalog: Array.from(allowedPermissions),
    })
}

export async function PUT(request: NextRequest) {
    const context = await getADMContext()
    if ("response" in context) return context.response

    let input: { username?: string; role?: string; permissions?: string[] }
    try {
        input = await request.json()
    } catch {
        return NextResponse.json({ ok: false, message: "Corpo JSON inválido." }, { status: 400 })
    }

    const username = input.username?.trim()
    const role = input.role
    const permissions = input.permissions || []
    if (!username || (role !== "staff" && role !== "none") || !Array.isArray(permissions) ||
        permissions.some(permission => typeof permission !== "string" || !allowedPermissions.has(permission)) ||
        new Set(permissions).size !== permissions.length) {
        return NextResponse.json({ ok: false, message: "Cargo ou permissões inválidos." }, { status: 400 })
    }

    const { data: target, error: targetError } = await context.db
        .from("accounts")
        .select("id, username")
        .ilike("username", username)
        .maybeSingle()

    if (targetError || !target) {
        return NextResponse.json({ ok: false, message: "Conta não encontrada." }, { status: 404 })
    }
    if (target.id === context.actor.id) {
        return NextResponse.json({ ok: false, message: "Você não pode alterar o próprio cargo ADM." }, { status: 409 })
    }

    const { data: existing } = await context.db
        .from("account_staff_roles")
        .select("role, permissions")
        .eq("account_id", target.id)
        .maybeSingle()

    if (existing?.role === "adm") {
        return NextResponse.json({ ok: false, message: "O cargo ADM não pode ser alterado por esta tela." }, { status: 403 })
    }

    const { error } = role === "none"
        ? await context.db.from("account_staff_roles").delete().eq("account_id", target.id)
        : await context.db.from("account_staff_roles").upsert({
            account_id: target.id,
            role: "staff",
            permissions,
            updated_at: new Date().toISOString(),
        }, { onConflict: "account_id" })

    if (error) return NextResponse.json({ ok: false, message: "Não foi possível salvar as permissões." }, { status: 500 })

    const { error: auditError } = await context.db.from("staff_role_audit").insert({
        actor_account_id: context.actor.id,
        target_account_id: target.id,
        action: role === "none" ? "staff_removed" : existing ? "staff_updated" : "staff_granted",
        old_role: existing?.role || null,
        new_role: role === "none" ? null : "staff",
        old_permissions: existing?.permissions || [],
        new_permissions: role === "none" ? [] : permissions,
    })

    if (auditError) return NextResponse.json({ ok: false, message: "Alteração salva, mas o histórico falhou. Verifique a auditoria." }, { status: 500 })

    return NextResponse.json({ ok: true, message: role === "none" ? "Cargo Staff removido." : "Permissões Staff atualizadas." })
}
