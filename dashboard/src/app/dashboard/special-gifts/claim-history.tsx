import { createAdminClient } from "@/lib/supabase/admin"
import { readAdminSessionFromRequest } from "@/lib/server/admin-session"

export default async function ClaimHistory({ characterId }: { characterId?: string }) {
    if (!(await readAdminSessionFromRequest())) return null
    const db = createAdminClient()
    let query = db.schema("player").from("special_gift_claim")
        .select("campaign_id,character_id,reserved_at,delivered_at")
        .order("reserved_at", { ascending: false }).limit(100)
    const valid = !characterId || (/^\d{1,19}$/.test(characterId) && BigInt(characterId) > BigInt(0) && BigInt(characterId) <= BigInt("9223372036854775807"))
    if (characterId && valid) query = query.eq("character_id", characterId)
    const { data, error } = valid ? await query : { data: null, error: null }
    const format = (value: string) => new Date(value).toLocaleString("pt-BR", { timeZone: "America/Sao_Paulo" })
    return (
        <section className="space-y-3 rounded-lg border bg-card p-5">
            <h2 className="text-lg font-semibold">Histórico individual de resgates</h2>
            <form action="/dashboard/special-gifts" method="get" className="flex flex-wrap items-end gap-2">
                <label className="block space-y-1">
                    <span>ID do personagem</span>
                    <input name="characterId" defaultValue={characterId || ""} inputMode="numeric" className="block rounded border bg-background p-2" />
                </label>
                <button className="rounded border px-4 py-2" type="submit">Pesquisar</button>
            </form>
            <p className="text-sm text-muted-foreground">Últimos 100 resgates da consulta. Horário de Brasília.</p>
            {!valid ? <p role="alert">ID inválido.</p> : error ? <p role="alert">Não foi possível consultar os resgates.</p> : !data?.length ? <p>Nenhum resgate registrado.</p> : (
                <div className="overflow-x-auto"><table className="w-full text-left text-sm">
                    <thead><tr>{["Distribuição", "Personagem", "Reserva", "Entrega", "Status"].map(label => <th key={label} className="p-2">{label}</th>)}</tr></thead>
                    <tbody>{data.map(row => <tr key={row.campaign_id + ":" + row.character_id} className="border-t">
                        <td className="p-2">{row.campaign_id}</td><td className="p-2">{row.character_id}</td>
                        <td className="p-2">{format(row.reserved_at)}</td><td className="p-2">{row.delivered_at ? format(row.delivered_at) : "—"}</td>
                        <td className="p-2">{row.delivered_at ? "Entregue" : "Pendente de conferência"}</td>
                    </tr>)}</tbody>
                </table></div>
            )}
            <p className="text-xs text-muted-foreground">Uma reserva pendente não comprova falha na entrega. Nenhum reenvio automático é realizado.</p>
        </section>
    )
}
