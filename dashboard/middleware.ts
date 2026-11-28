import { NextResponse, type NextRequest } from "next/server"

import { isAdminUser } from "@/lib/admin-auth"
import { updateSession } from "@/lib/supabase/middleware"

export async function middleware(request: NextRequest) {
    const pathname = request.nextUrl.pathname
    const isDashboard = pathname.startsWith("/dashboard")
    const isLogin = pathname === "/login"

    if (!isDashboard && !isLogin) return NextResponse.next()

    const { user, supabaseResponse } = await updateSession(request)
    const authorized = isAdminUser(user)

    if (isDashboard && !authorized) {
        const loginURL = new URL("/login", request.url)
        loginURL.searchParams.set("next", pathname)
        return NextResponse.redirect(loginURL)
    }

    if (isLogin && authorized) {
        return NextResponse.redirect(new URL("/dashboard", request.url))
    }

    return supabaseResponse
}

export const config = {
    matcher: [
        "/((?!_next/static|_next/image|favicon.ico|.*\\.(?:svg|png|jpg|jpeg|gif|webp)$).*)",
    ],
}
