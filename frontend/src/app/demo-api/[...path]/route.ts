import { cookies } from 'next/headers';
import { NextResponse } from 'next/server';
import { demoCookie, demoGet, demoRole, demoUser, isDemo } from '@/lib/demo';
import { demoQuizAnswer } from '@/lib/demo-learn';
import { demoMockSubmit } from '@/lib/demo-mock-test';
import { demoPracticeSubmit } from '@/lib/demo-practice';
import { demoPreTestResult } from '@/lib/demo-pre-test';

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

    const quiz = /^learn\/(\d+)\/quiz\/(\d+)$/.exec(action);
    if (quiz && (await demoRole())) {
        const body = (await request.json().catch(() => ({}))) as { selected?: number };
        const result = demoQuizAnswer(Number(quiz[1]), Number(quiz[2]), body.selected ?? -1);

        return result ? NextResponse.json(result) : notAvailable();
    }

    if (action === 'pretest/attempts' && (await demoRole())) {
        const body = (await request.json().catch(() => ({}))) as { answers?: Parameters<typeof demoPreTestResult>[0] };

        return NextResponse.json(demoPreTestResult(body.answers ?? []));
    }

    const attempt = /^practice\/(\d+)\/attempts$/.exec(action);
    if (attempt && (await demoRole())) {
        const body = (await request.json().catch(() => ({}))) as { answers?: Parameters<typeof demoPracticeSubmit>[1] };
        const result = demoPracticeSubmit(Number(attempt[1]), body.answers ?? []);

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

    return write(request, { params });
}

const adminLists: Record<string, string> = { materials: '/admin/materials', 'practice-sets': '/admin/practice', 'mock-tests': '/admin/mock-tests' };

const demoReadOnly = () => NextResponse.json({ message: 'Changes are not saved in demo mode.' }, { status: 403 });

async function write(request: Request, { params }: Context) {
    if (!isDemo) {
        return notAvailable();
    }
    const role = await demoRole();
    if (!role) {
        return NextResponse.json({ message: 'Please log in first.', redirect: '/login' }, { status: 401 });
    }
    const [scope, kind] = (await params).path;
    if (scope === 'admin' && Object.hasOwn(adminLists, kind) && role === 'admin' && request.method !== 'DELETE') {
        return NextResponse.json({ message: 'Saved. Demo mode does not keep changes.', redirect: adminLists[kind], material: { id: 1, minutes: 1, video_url: null }, set: { id: 1, audio_url: null } });
    }

    return demoReadOnly();
}

export { write as PUT, write as PATCH, write as DELETE };
