import { createAdminClient } from "@/lib/supabase/admin"
import { readAdminSessionFromRequest } from "@/lib/server/admin-session"

export default async function ClaimHistory({ characterId, characterName }: { characterId?: string; characterName?: string }) {
    if (!(await readAdminSessionFromRequest())) return null
    const db = createAdminClient()
    let query = db.schema("player").from("special_gift_claim")
        .select("campaign_id,character_id,reserved_at,delivered_at")
        .order("reserved_at", { ascending: false }).limit(100)
    const valid = !characterId || (/^\d{1,19}$/.test(characterId) && BigInt(characterId) > BigInt(0) && BigInt(characterId) <= BigInt("9223372036854775807"))
    if (characterId && valid) query = query.eq("character_id", characterId)
    const name = characterName?.trim() || ""
    const nameValid = name.length <= 100
    const matches = name && nameValid ? await db.schema("player").from("characters").select("id").ilike("name", name.replace(/[\\%_]/g, value => "\\" + value)).limit(101) : null
    const tooMany = (matches?.data?.length || 0) > 100
    if (matches?.data?.length && !tooMany) query = query.in("character_id", matches.data.map(row => row.id))
    const { data, error } = valid && nameValid && !matches?.error && !tooMany && (!name || matches?.data?.length) ? await query : { data: null, error: matches?.error || null }
    const characterIds = [...new Set((data || []).map(row => row.character_id))]
    const campaignIds = [...new Set((data || []).map(row => row.campaign_id))]
    const [characters, campaigns] = await Promise.all([
        characterIds.length ? db.schema("player").from("characters").select("id,name").in("id", characterIds) : Promise.resolve({ data: [], error: null }),
        campaignIds.length ? db.schema("player").from("special_gift_campaign").select("id,item_id,quantity").in("id", campaignIds) : Promise.resolve({ data: [], error: null }),
    ])
    const characterNames = new Map((characters.data || []).map(row => [String(row.id), row.name]))
    const campaignDetails = new Map((campaigns.data || []).map(row => [String(row.id), row]))
    const itemIds = [...new Set((campaigns.data || []).map(row => row.item_id))]
    const items = itemIds.length ? await db.from("vw_item_source").select("item_id,name").eq("template_table_id", 29).in("item_id", itemIds) : { data: [], error: null }
    const itemNames = new Map((items.data || []).map(row => [String(row.item_id), row.name]))
    const format = (value: string) => new Date(value).toLocaleString("pt-BR", { timeZone: "America/Sao_Paulo" })
    return (
        <section className="space-y-3 rounded-lg border bg-card p-5">
            <h2 className="text-lg font-semibold">Histórico individual de resgates</h2>
            <form action="/dashboard/special-gifts" method="get" className="flex flex-wrap items-end gap-2">
                <label className="block space-y-1">
                    <span>ID do personagem</span>
                    <input name="characterId" defaultValue={characterId || ""} inputMode="numeric" className="block rounded border bg-background p-2" />
                </label>
                <label className="block space-y-1">
                    <span>Nome exato do personagem</span>
                    <input name="characterName" maxLength={100} defaultValue={characterName || ""} className="block rounded border bg-background p-2" />
                </label>
                <button className="rounded border px-4 py-2" type="submit">Pesquisar</button>
            </form>
            <p className="text-sm text-muted-foreground">Últimos 100 resgates da consulta. Horário de Brasília.</p>
            {!valid ? <p role="alert">ID inválido.</p> : !nameValid ? <p role="alert">Nome muito longo.</p> : tooMany ? <p role="alert">Muitos personagens encontrados. Pesquise pelo ID.</p> : error ? <p role="alert">Não foi possível consultar os resgates.</p> : !data?.length ? <p>Nenhum resgate registrado.</p> : (
                <div className="overflow-x-auto"><table className="w-full text-left text-sm">
                    <thead><tr>{["Distribuição", "Personagem", "Item", "Quantidade", "Reserva", "Entrega", "Status"].map(label => <th key={label} className="p-2">{label}</th>)}</tr></thead>
                    <tbody>{data.map(row => <tr key={row.campaign_id + ":" + row.character_id} className="border-t">
                        <td className="p-2">{row.campaign_id}</td><td className="p-2">{characterNames.get(String(row.character_id)) || "Nome indisponível"} (ID {row.character_id})</td>
                        <td className="p-2">{itemNames.get(String(campaignDetails.get(String(row.campaign_id))?.item_id)) || campaignDetails.get(String(row.campaign_id))?.item_id || "Indisponível"}</td>
                        <td className="p-2">{campaignDetails.get(String(row.campaign_id))?.quantity ?? "Indisponível"}</td>
                        <td className="p-2">{format(row.reserved_at)}</td><td className="p-2">{row.delivered_at ? format(row.delivered_at) : "—"}</td>
                        <td className="p-2">{row.delivered_at ? "Entregue" : "Pendente de conferência"}</td>
                    </tr>)}</tbody>
                </table></div>
            )}
            {(characters.error || campaigns.error || items.error) && <p role="alert">Alguns detalhes do catálogo ou dos personagens estão indisponíveis.</p>}
            <p className="text-xs text-muted-foreground">Uma reserva pendente não comprova falha na entrega. Nenhum reenvio automático é realizado.</p>
        </section>
    )
}
