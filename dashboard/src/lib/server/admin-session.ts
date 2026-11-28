import { createClient } from "@/lib/supabase/server"
import {
    type AdminSession,
    getAdminSecret,
    getAdminDisplayName,
    isAdminUser,
} from "@/lib/admin-auth"

async function buildVerifiedSession(): Promise<AdminSession | null> {
    const secret = getAdminSecret()
    if (!secret) return null

    try {
        const supabase = await createClient()
        const { data: { user }, error } = await supabase.auth.getUser()
        if (error || !user || !isAdminUser(user)) return null
        return {
            secret,
            user: getAdminDisplayName(user.email || user.id),
        }
    } catch {
        return null
    }
}

export async function readAdminSessionFromCookies(): Promise<AdminSession | null> {
    return buildVerifiedSession()
}

export async function readAdminSessionFromRequest(
    _request?: unknown
): Promise<AdminSession | null> {
    return buildVerifiedSession()
}
