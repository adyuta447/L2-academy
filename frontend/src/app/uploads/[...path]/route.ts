import { NextResponse } from 'next/server';
import { demoRole, isDemo } from '@/lib/demo';

const apiUrl = process.env.API_URL ?? 'http://localhost:8080';
const allowed = /^admin\/(materials\/\d+\/video|practice-sets\/\d+\/audio)$/;

export async function POST(request: Request, { params }: RouteContext<'/uploads/[...path]'>) {
    const path = (await params).path.join('/');
    if (!allowed.test(path)) {
        return NextResponse.json({ message: 'Not found.' }, { status: 404 });
    }
    if (isDemo) {
        return (await demoRole()) === 'admin'
            ? NextResponse.json({ material: { id: 1, minutes: 1, video_url: null }, set: { id: 1, audio_url: null } })
            : NextResponse.json({ message: 'You do not have access to this page.' }, { status: 403 });
    }

    const headers = new Headers({ Accept: 'application/json' });
    for (const name of ['content-type', 'content-length', 'cookie', 'origin']) {
        const value = request.headers.get(name);
        if (value) {
            headers.set(name, value);
        }
    }

    try {
        const response = await fetch(`${apiUrl}/api/${path}${new URL(request.url).search}`, { method: 'POST', headers, body: request.body, duplex: 'half' } as RequestInit);

        return new NextResponse(response.body, { status: response.status, headers: { 'Content-Type': response.headers.get('content-type') ?? 'application/json' } });
    } catch {
        return NextResponse.json({ message: 'The upload was interrupted. Please try again.' }, { status: 502 });
    }
}
