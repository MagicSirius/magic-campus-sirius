import { redirect } from "next/navigation"
import { readAdminSessionFromRequest } from "@/lib/server/admin-session"
import SpecialGiftForm from "./special-gift-form"
import CampaignHistory from "./campaign-history"
import ClaimHistory from "./claim-history"

export const dynamic = "force-dynamic"

export default async function SpecialGiftsPage({ searchParams }: { searchParams: Promise<{ characterId?: string | string[]; characterName?: string | string[] }> }) {
    if (!(await readAdminSessionFromRequest())) redirect("/dashboard")
    const params = await searchParams
    const characterId = typeof params.characterId === "string" ? params.characterId : undefined
    const characterName = typeof params.characterName === "string" ? params.characterName : undefined
    return (
        <div className="space-y-6 p-6">
            <h1 className="text-2xl font-bold">Presentes especiais</h1>
            <p className="text-muted-foreground">Configure presentes para os jogadores do servidor.</p>
            <SpecialGiftForm />
            <CampaignHistory />
            <ClaimHistory characterId={characterId} characterName={characterName} />
        </div>
    )
}
