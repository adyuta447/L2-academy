import { cookies } from 'next/headers';
import { NextResponse } from 'next/server';
import { demoCookie, demoGet, demoRole, demoUser, isDemo } from '@/lib/demo';
import { demoQuiz } from '@/lib/demo-learn';
import { demoMockSubmit } from '@/lib/demo-mock-test';
import { demoPracticeCheck } from '@/lib/demo-practice';

type Context = { params: Promise<{ path: string[] }> };

const notAvailable = () => NextResponse.json({ message: 'This is not available in demo mode yet.' }, { status: 404 });

export async function GET(request: Request, { params }: Context) {
    if (!isDemo) {
        return notAvailable();
    }

    const path = `/api/${(await params).path.join('/')}${new URL(request.url).search}`;
    const role = await demoRole();

    if (path === '/api/auth/me') {
        return NextResponse.json({ user: role ? demoUser(role) : null });
    }
    if (!role) {
        return NextResponse.json({ message: 'Please log in first.', redirect: '/login' }, { status: 401 });
    }

    const data = demoGet(path, role);

    return data === undefined ? notAvailable() : NextResponse.json(data);
}

export async function POST(request: Request, { params }: Context) {
    if (!isDemo) {
        return notAvailable();
    }

    const action = (await params).path.join('/');

    if (action === 'auth/login' || action === 'auth/register') {
        const body = (await request.json().catch(() => ({}))) as { email?: string };
        const role = body.email?.toLowerCase().startsWith('admin') ? 'admin' : 'user';
        (await cookies()).set(demoCookie, role, { httpOnly: true, sameSite: 'lax', path: '/' });

        return NextResponse.json({ redirect: '/dashboard' });
    }

    if (action === 'auth/logout') {
        (await cookies()).delete(demoCookie);

        return NextResponse.json({ redirect: '/' });
    }

    const quiz = /^learn\/(\d+)\/quiz$/.exec(action);
    if (quiz && (await demoRole())) {
        const body = (await request.json().catch(() => ({}))) as { answers?: Record<string, number> };
        const result = demoQuiz(Number(quiz[1]), body.answers ?? {});

        return result ? NextResponse.json(result) : notAvailable();
    }

    const check = /^practice\/(\d+)\/check$/.exec(action);
    if (check && (await demoRole())) {
        const body = (await request.json().catch(() => ({}))) as { answers?: Record<string, number> };
        const result = demoPracticeCheck(Number(check[1]), body.answers ?? {});

        return result ? NextResponse.json(result) : notAvailable();
    }

    if (action === 'notifications/read' && (await demoRole())) {
        return NextResponse.json({});
    }

    const submit = /^mock-tests\/(\d+)\/submit$/.exec(action);
    if (submit && (await demoRole())) {
        const body = (await request.json().catch(() => ({}))) as { answers?: Record<string, number> };
        const result = demoMockSubmit(Number(submit[1]), body.answers ?? {});

        return result ? NextResponse.json(result) : notAvailable();
    }

    return write();
}

const demoReadOnly = () => NextResponse.json({ message: 'Changes are not saved in demo mode.' }, { status: 403 });

async function write() {
    if (!isDemo) {
        return notAvailable();
    }
    if (!(await demoRole())) {
        return NextResponse.json({ message: 'Please log in first.', redirect: '/login' }, { status: 401 });
    }

    return demoReadOnly();
}

export { write as PUT, write as PATCH, write as DELETE };
