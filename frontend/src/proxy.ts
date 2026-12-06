import { NextResponse } from 'next/server';
import type { NextRequest } from 'next/server';

const apiUrl = process.env.API_URL ?? 'http://localhost:8080';

export async function proxy(request: NextRequest) {
    if (process.env.DEMO_MODE === 'true') {
        return NextResponse.next();
    }

    const refreshed = await fetch(`${apiUrl}/api/auth/refresh`, {
        method: 'POST',
        headers: { Accept: 'application/json', Cookie: request.headers.get('cookie') ?? '', Origin: process.env.APP_URL ?? request.nextUrl.origin },
        cache: 'no-store',
    }).catch(() => null);
    const cookies = refreshed?.headers.getSetCookie() ?? [];

    for (const cookie of cookies) {
        const [pair] = cookie.split(';');
        const name = pair.slice(0, pair.indexOf('='));
        const value = pair.slice(pair.indexOf('=') + 1);
        if (value) {
            request.cookies.set(name, value);
        } else {
            request.cookies.delete(name);
        }
    }

    const response = NextResponse.next({ request: { headers: request.headers } });
    for (const cookie of cookies) {
        response.headers.append('Set-Cookie', cookie);
    }

    return response;
}

export const config = {
    matcher: [
        {
            source: '/((?!_next/|api/|uploads/|.*\\..*).*)',
            has: [{ type: 'cookie', key: 'l2_refresh' }],
            missing: [{ type: 'cookie', key: 'l2_access' }],
        },
    ],
};
