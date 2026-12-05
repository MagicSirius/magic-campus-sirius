import { redirect } from "next/navigation"
import { readAdminSessionFromRequest } from "@/lib/server/admin-session"
import SpecialGiftForm from "./special-gift-form"

export const dynamic = "force-dynamic"

export default async function SpecialGiftsPage() {
    if (!(await readAdminSessionFromRequest())) redirect("/dashboard")
    return (
        <div className="space-y-6 p-6">
            <h1 className="text-2xl font-bold">Presentes especiais</h1>
            <p className="text-muted-foreground">Configure presentes para os jogadores do servidor.</p>
            <SpecialGiftForm />
        </div>
    )
}
