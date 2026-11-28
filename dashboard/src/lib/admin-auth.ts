import type { User } from "@supabase/supabase-js"

export const DEFAULT_ADMIN_USER = "Admin"

export type AdminSession = {
    secret: string
    user: string
}

export function getAdminDisplayName(user: string): string {
    return user.trim() || DEFAULT_ADMIN_USER
}

export function getAdminSecret(): string {
    return (process.env.ADMIN_SECRET || "").trim()
}

/** Only explicitly allowlisted Supabase accounts may use admin features. */
export function isAdminUser(user: Pick<User, "email"> | null | undefined): boolean {
    if (!user?.email) return false
    const allowedEmails = (process.env.ADMIN_ALLOWED_EMAILS || "")
        .split(",")
        .map(email => email.trim().toLowerCase())
        .filter(Boolean)
    return allowedEmails.includes(user.email.trim().toLowerCase())
}
