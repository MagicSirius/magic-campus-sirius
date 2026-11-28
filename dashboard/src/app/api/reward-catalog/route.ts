import { NextRequest, NextResponse } from "next/server"

import { readAdminSessionFromRequest } from "@/lib/server/admin-session"
import { createAdminClient } from "@/lib/supabase/admin"

export const dynamic = "force-dynamic"

type RewardEntryInput = {
    awardType: number
    awardId: number
    quantity: number
    probability?: number
    bound?: boolean
    quality?: number
}

type RewardSetInput = {
    id?: number
    systemKey: string
    name: string
    description?: string
    enabled?: boolean
    startsAt?: string | null
    endsAt?: string | null
    sourceStatus?: "unverified" | "verified_original" | "custom"
    sourceNotes?: string
    entries: RewardEntryInput[]
}

function validPayload(value: unknown): value is RewardSetInput {
    if (!value || typeof value !== "object") return false
    const p = value as Partial<RewardSetInput>
    return typeof p.systemKey === "string" && p.systemKey.trim().length > 0 &&
        typeof p.name === "string" && p.name.trim().length > 0 &&
        Array.isArray(p.entries) && p.entries.every(e =>
            Number.isInteger(e.awardType) && e.awardType > 0 &&
            Number.isInteger(e.awardId) && e.awardId > 0 &&
            Number.isInteger(e.quantity) && e.quantity > 0 &&
            (e.probability === undefined || (Number.isFinite(e.probability) && e.probability >= 0 && e.probability <= 100))
        )
}

async function requireAdmin(request: NextRequest) {
    return readAdminSessionFromRequest(request)
}

export async function GET(request: NextRequest) {
    if (!(await requireAdmin(request))) return NextResponse.json({ message: "Acesso administrativo necessário." }, { status: 401 })
    const db = createAdminClient()
    const { data, error } = await db.from("admin_reward_sets").select("*, entries:admin_reward_set_entries(*)").order("updated_at", { ascending: false })
    if (error) return NextResponse.json({ message: error.message }, { status: 500 })
    return NextResponse.json({ sets: data || [] })
}

export async function POST(request: NextRequest) {
    if (!(await requireAdmin(request))) return NextResponse.json({ message: "Acesso administrativo necessário." }, { status: 401 })
    const payload: unknown = await request.json().catch(() => null)
    if (!validPayload(payload)) return NextResponse.json({ message: "Dados da recompensa inválidos." }, { status: 400 })
    const db = createAdminClient()
    const { data: set, error } = await db.from("admin_reward_sets").insert({
        system_key: payload.systemKey.trim(), name: payload.name.trim(),
        description: payload.description || "", enabled: false,
        starts_at: payload.startsAt || null, ends_at: payload.endsAt || null,
        source_status: payload.sourceStatus || "unverified",
        source_notes: payload.sourceNotes || "",
    }).select("id").single()
    if (error || !set) return NextResponse.json({ message: error?.message || "Não foi possível criar o conjunto." }, { status: 500 })
    if (payload.entries.length) {
        const { error: entryError } = await db.from("admin_reward_set_entries").insert(payload.entries.map((entry, index) => ({
            reward_set_id: set.id, sort_order: index, award_type: entry.awardType,
            award_id: entry.awardId, quantity: entry.quantity, probability: entry.probability ?? 100,
            bound: entry.bound ?? false, quality: entry.quality ?? 0,
        })))
        if (entryError) {
            await db.from("admin_reward_sets").delete().eq("id", set.id)
            return NextResponse.json({ message: entryError.message }, { status: 500 })
        }
    }
    return NextResponse.json({ ok: true, id: set.id })
}

export async function PUT(request: NextRequest) {
    if (!(await requireAdmin(request))) return NextResponse.json({ message: "Acesso administrativo necessário." }, { status: 401 })
    const payload: unknown = await request.json().catch(() => null)
    if (!validPayload(payload) || !Number.isInteger(payload.id) || (payload.id || 0) <= 0)
        return NextResponse.json({ message: "Dados da recompensa inválidos." }, { status: 400 })
    const db = createAdminClient()
    const { error } = await db.from("admin_reward_sets").update({
        system_key: payload.systemKey.trim(), name: payload.name.trim(),
        description: payload.description || "", enabled: payload.enabled ?? false,
        starts_at: payload.startsAt || null, ends_at: payload.endsAt || null,
        source_status: payload.sourceStatus || "unverified",
        source_notes: payload.sourceNotes || "", updated_at: new Date().toISOString(),
    }).eq("id", payload.id)
    if (error) return NextResponse.json({ message: error.message }, { status: 500 })
    const { error: deleteError } = await db.from("admin_reward_set_entries").delete().eq("reward_set_id", payload.id)
    if (deleteError) return NextResponse.json({ message: deleteError.message }, { status: 500 })
    if (payload.entries.length) {
        const { error: entryError } = await db.from("admin_reward_set_entries").insert(payload.entries.map((entry, index) => ({
            reward_set_id: payload.id, sort_order: index, award_type: entry.awardType,
            award_id: entry.awardId, quantity: entry.quantity, probability: entry.probability ?? 100,
            bound: entry.bound ?? false, quality: entry.quality ?? 0,
        })))
        if (entryError) return NextResponse.json({ message: entryError.message }, { status: 500 })
    }
    return NextResponse.json({ ok: true })
}

export async function DELETE(request: NextRequest) {
    if (!(await requireAdmin(request))) return NextResponse.json({ message: "Acesso administrativo necessário." }, { status: 401 })
    const id = Number(request.nextUrl.searchParams.get("id"))
    if (!Number.isInteger(id) || id <= 0) return NextResponse.json({ message: "ID inválido." }, { status: 400 })
    const db = createAdminClient()
    const { error } = await db.from("admin_reward_sets").delete().eq("id", id)
    if (error) return NextResponse.json({ message: error.message }, { status: 500 })
    return NextResponse.json({ ok: true })
}
