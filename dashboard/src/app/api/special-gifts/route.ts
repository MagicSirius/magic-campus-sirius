import { NextRequest, NextResponse } from "next/server"
import { readAdminSessionFromRequest, readDashboardSession } from "@/lib/server/admin-session"
import { createAdminClient } from "@/lib/supabase/admin"

export const dynamic = "force-dynamic"

export async function POST(request: NextRequest) {
    const session = await readDashboardSession()
    if (!session || session.role !== "adm") {
        return NextResponse.json({ ok: false, message: "Acesso exclusivo de ADM." }, { status: 403 })
    }
    if (request.headers.get("origin") !== request.nextUrl.origin) {
        return NextResponse.json({ ok: false, message: "Origem inválida." }, { status: 403 })
    }
    let input: Record<string, unknown>
    try {
        input = await request.json()
        if (!input || typeof input !== "object" || Array.isArray(input)) throw new Error()
    } catch {
        return NextResponse.json({ ok: false, message: "Dados inválidos." }, { status: 400 })
    }
    const { itemId, quantity, durationMinutes } = input
    if (typeof itemId !== "number" || !Number.isSafeInteger(itemId) || itemId <= 0 || itemId > 2147483647 ||
        typeof quantity !== "number" || !Number.isSafeInteger(quantity) || quantity < 1 || quantity > 100 ||
        typeof durationMinutes !== "number" || !Number.isSafeInteger(durationMinutes) || durationMinutes < 1 || durationMinutes > 1440) {
        return NextResponse.json({ ok: false, message: "Item, quantidade ou duração inválidos." }, { status: 400 })
    }
    const db = createAdminClient()
    const { data: items, error: lookupError } = await db.from("vw_item_source")
        .select("item_id,max_stack").eq("template_table_id", 29).eq("item_id", itemId).limit(1)
    if (lookupError) return NextResponse.json({ ok: false, message: "Falha ao consultar catálogo." }, { status: 500 })
    const maxStack = Number(items?.[0]?.max_stack)
    if (!items?.length || !Number.isSafeInteger(maxStack) || maxStack < 1 || quantity > maxStack) {
        return NextResponse.json({ ok: false, message: "Item inexistente ou quantidade acima da pilha permitida." }, { status: 400 })
    }
    // Explicit server-side rollout gate; disabled unless configured.
    if (process.env.SPECIAL_GIFT_CREATION_ENABLED !== "true") {
        return NextResponse.json({ ok: false, message: "Distribuição em manutenção." }, { status: 503 })
    }
    const now = new Date()
    const expires = new Date(now.getTime() + durationMinutes * 60000)
    const { data: campaign, error } = await db.schema("player").from("special_gift_campaign")
        .insert({ item_id: itemId, quantity, available_at: now.toISOString(), expires_at: expires.toISOString(), created_by_account_id: session.accountId })
        .select("id").single()
    if (error?.code === "23P01") return NextResponse.json({ ok: false, message: "Já existe uma distribuição neste período." }, { status: 409 })
    if (error || !campaign) return NextResponse.json({ ok: false, message: "Não foi possível confirmar a criação. Consulte o histórico antes de tentar novamente." }, { status: 500 })
    return NextResponse.json({ ok: true, campaignId: campaign.id, message: "Distribuição criada com sucesso." }, { status: 201 })
}

export async function GET(request: NextRequest) {
    if (!(await readAdminSessionFromRequest(request))) {
        return NextResponse.json({ ok: false, message: "Acesso exclusivo de ADM." }, { status: 403 })
    }
    const search = (request.nextUrl.searchParams.get("search") || "").trim().slice(0, 100)
    if (!search) return NextResponse.json({ items: [] })
    const db = createAdminClient()
    let query = db.from("vw_item_source").select("item_id,name,max_stack").eq("template_table_id", 29)
    if (/^\d+$/.test(search)) {
        const id = Number(search)
        if (!Number.isSafeInteger(id) || id < 1 || id > 2147483647) return NextResponse.json({ items: [] })
        query = query.eq("item_id", id)
    } else {
        query = query.ilike("name", "%" + search.replace(/[\\%_]/g, "\\$&") + "%")
    }
    const { data, error } = await query.order("item_id").limit(30)
    if (error) return NextResponse.json({ message: "Falha ao consultar catálogo." }, { status: 500 })
    return NextResponse.json({ items: data || [] })
}
