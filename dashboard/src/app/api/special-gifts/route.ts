import { NextRequest, NextResponse } from "next/server"
import { readAdminSessionFromRequest } from "@/lib/server/admin-session"
import { createAdminClient } from "@/lib/supabase/admin"

export const dynamic = "force-dynamic"

export async function POST(request: NextRequest) {
    if (!(await readAdminSessionFromRequest(request))) {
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
    if (typeof itemId !== "number" || !Number.isSafeInteger(itemId) || itemId <= 0 ||
        typeof quantity !== "number" || !Number.isSafeInteger(quantity) || quantity < 1 || quantity > 100 ||
        typeof durationMinutes !== "number" || !Number.isSafeInteger(durationMinutes) || durationMinutes < 1 || durationMinutes > 1440) {
        return NextResponse.json({ ok: false, message: "Item, quantidade ou duração inválidos." }, { status: 400 })
    }
    const db = createAdminClient()
    const { data: items, error: lookupError } = await db.from("vw_item_source")
        .select("item_id,max_stack").eq("template_table_id", 29).eq("item_id", itemId).limit(1)
    if (lookupError) return NextResponse.json({ ok: false, message: "Falha ao consultar catálogo." }, { status: 500 })
    if (!items?.length || quantity > Number(items[0].max_stack)) {
        return NextResponse.json({ ok: false, message: "Item inexistente ou quantidade acima da pilha permitida." }, { status: 400 })
    }
    // Campaign creation remains disabled until the game server can deliver it.
    return NextResponse.json({ ok: false, message: "Distribuição em manutenção." }, { status: 503 })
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
