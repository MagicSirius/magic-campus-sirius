import { createAdminClient } from "@/lib/supabase/admin"
import { readAdminSessionFromRequest } from "@/lib/server/admin-session"

export default async function CampaignHistory() {
    if (!(await readAdminSessionFromRequest())) return null
    const db = createAdminClient()
    const { data, error } = await db.schema("player").from("special_gift_campaign")
        .select("id,item_id,quantity,available_at,expires_at").order("id", { ascending: false }).limit(50)
    if (error) return <p role="alert">Não foi possível consultar o histórico de distribuições.</p>
    const campaigns = await Promise.all((data || []).map(async campaign => {
        const [reserved, delivered] = await Promise.all([
            db.schema("player").from("special_gift_claim").select("campaign_id", { count: "exact", head: true }).eq("campaign_id", campaign.id),
            db.schema("player").from("special_gift_claim").select("campaign_id", { count: "exact", head: true }).eq("campaign_id", campaign.id).not("delivered_at", "is", null),
        ])
        return { ...campaign, reserved: reserved.error ? null : reserved.count, delivered: delivered.error ? null : delivered.count }
    }))
    const now = Date.now()
    const format = (value: string) => new Date(value).toLocaleString("pt-BR", { timeZone: "America/Sao_Paulo" })
    return (
        <section className="space-y-3 rounded-lg border bg-card p-5">
            <h2 className="text-lg font-semibold">Histórico de distribuições</h2>
            <p className="text-sm text-muted-foreground">Últimas 50 distribuições. Horário de Brasília.</p>
            {!campaigns.length ? <p>Nenhuma distribuição registrada.</p> : (
                <div className="overflow-x-auto">
                    <table className="w-full text-left text-sm">
                        <thead><tr>{["ID", "Item", "Quantidade", "Início", "Expiração", "Status", "Entregues", "Pendentes"].map(label => <th className="p-2" key={label}>{label}</th>)}</tr></thead>
                        <tbody>{campaigns.map(c => <tr key={c.id} className="border-t">
                            <td className="p-2">{c.id}</td><td className="p-2">{c.item_id}</td><td className="p-2">{c.quantity}</td>
                            <td className="p-2">{format(c.available_at)}</td><td className="p-2">{format(c.expires_at)}</td>
                            <td className="p-2">{Date.parse(c.expires_at) <= now ? "Expirada" : Date.parse(c.available_at) > now ? "Agendada" : "Ativa"}</td>
                            <td className="p-2">{c.delivered ?? "Indisponível"}</td>
                            <td className="p-2">{c.reserved === null || c.delivered === null ? "Indisponível" : Math.max(0, c.reserved - c.delivered)}</td>
                        </tr>)}</tbody>
                    </table>
                </div>
            )}
            <p className="text-xs text-muted-foreground">Pendentes são reservas sem confirmação de entrega; não representam necessariamente falhas.</p>
        </section>
    )
}
