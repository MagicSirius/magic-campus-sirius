import { NextRequest, NextResponse } from "next/server"

import { readDashboardSession } from "@/lib/server/admin-session"
import { createAdminClient } from "@/lib/supabase/admin"
import { jsonError } from "@/lib/api/response"

export const dynamic = "force-dynamic"

export async function PATCH(request: NextRequest, { params }: { params: Promise<{ id: string }> }) {
    const session = await readDashboardSession()
    if (!session || session.role !== "adm") return NextResponse.json({ code: "admin_required", message: "Somente um ADM pode alterar o e-mail de uma conta." }, { status: 403 })

    const { id } = await params
    const playerId = Number(id)
    if (!Number.isSafeInteger(playerId) || playerId <= 0) return jsonError({ code: "invalid_player_id", message: "ID de jogador inválido.", status: 400 })

    let body: { email?: unknown }
    try { body = await request.json() } catch { return jsonError({ code: "invalid_body", message: "Dados inválidos.", status: 400 }) }
    const email = typeof body.email === "string" ? body.email.trim().toLowerCase() : ""
    if (!/^[^\\s@]+@[^\\s@]+\\.[^\\s@]+$/.test(email) || email.length > 254) return jsonError({ code: "invalid_email", message: "Informe um e-mail válido.", status: 400 })

    const db = createAdminClient()
    const { data: character, error: characterError } = await db.schema("player").from("characters_full").select("account_id").eq("id", playerId).maybeSingle()
    if (characterError) return jsonError({ code: "player_lookup_failed", message: "Não foi possível localizar o jogador.", status: 500 })
    if (!character?.account_id) return jsonError({ code: "player_not_found", message: "Jogador não encontrado.", status: 404 })

    const { data: account, error: accountError } = await db.from("accounts").select("id, email").eq("id", character.account_id).maybeSingle()
    if (accountError || !account) return jsonError({ code: "account_not_found", message: "Conta do jogador não encontrada.", status: 404 })
    if (String(account.email || "").toLowerCase() === email) return NextResponse.json({ ok: true, email, unchanged: true })

    const { data: duplicate, error: duplicateError } = await db.from("accounts").select("id").ilike("email", email).neq("id", account.id).maybeSingle()
    if (duplicateError) return jsonError({ code: "email_check_failed", message: "Não foi possível validar a disponibilidade do e-mail.", status: 500 })
    if (duplicate) return jsonError({ code: "email_in_use", message: "Este e-mail já está vinculado a outra conta.", status: 409 })

    const { error: updateError } = await db.from("accounts").update({ email }).eq("id", account.id)
    if (updateError) return jsonError({ code: "email_update_failed", message: "Não foi possível atualizar o e-mail da conta.", status: 500 })
    return NextResponse.json({ ok: true, email })
}
