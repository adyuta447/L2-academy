import 'server-only';
import { cookies } from 'next/headers';
import type { User } from '@/types';
import type { DashboardData } from '@/types/dashboard';
import { demoLearn, demoLesson } from '@/lib/demo-learn';

export const isDemo = process.env.DEMO_MODE === 'true';

export const demoCookie = 'l2_demo_role';

export type DemoRole = 'user' | 'admin';

export async function demoRole(): Promise<DemoRole | null> {
    const role = (await cookies()).get(demoCookie)?.value;

    return role === 'admin' || role === 'user' ? role : null;
}

export function demoUser(role: DemoRole): User {
    return {
        id: 1,
        name: role === 'admin' ? 'Demo Admin' : 'Demo Learner',
        email: role === 'admin' ? 'admin@demo.l2' : 'learner@demo.l2',
        role,
        email_verified_at: '2026-01-01T00:00:00Z',
    } as User;
}

const posts: DashboardData['featured_posts'] = [
    { slug: 'listening-habits', title: 'Five habits that lift your listening score', excerpt: 'Short daily drills beat long weekend sessions.', category: 'Listening', image: '/images/landing/1.jpg', alt: 'A student working on a laptop' },
    { slug: 'toefl-structure', title: 'How the TOEFL ITP structure section works', excerpt: 'What each question type is really testing.', category: 'TOEFL ITP', image: '/images/landing/5.jpg', alt: 'A laptop on a wooden desk' },
];

function demoDashboard(role: DemoRole): DashboardData {
    const learnLevels = demoLearn(null).levels;
    const inThreeMonths = new Date();
    inThreeMonths.setMonth(inThreeMonths.getMonth() + 3);

    return {
        level: 'B1',
        progress: { materials_done: learnLevels.reduce((sum, item) => sum + item.done, 0), materials_total: learnLevels.reduce((sum, item) => sum + item.total, 0), practices_done: 9, practices_total: 30, mock_tests_done: 2 },
        streak: { current: 12, longest: 30, activity: Array.from({ length: 140 }, (_, day) => (day % 9 === 0 ? 0 : (day * 7) % 4)) },
        access: { kind: 'subscription', plan: 'Pro D', ends_at: inThreeMonths.toISOString() },
        last_activity: { kind: 'material', id: 304, title: 'Main idea in short conversations', skill: 'listening', level: 'B1' },
        featured_posts: posts,
        admin: role === 'admin' ? { materials: 48, practice_sets: 30, mock_tests: 6, active_learners: 214 } : null,
    };
}

export function demoGet(fullPath: string, role: DemoRole): unknown {
    const { pathname: path, searchParams } = new URL(fullPath, 'http://demo');

    if (path === '/api/learn') {
        return demoLearn(searchParams.get('level'));
    }
    const lesson = /^\/api\/learn\/(\d+)$/.exec(path);
    if (lesson) {
        return demoLesson(Number(lesson[1]));
    }
    if (path === '/api/dashboard') {
        return demoDashboard(role);
    }
    if (path === '/api/profile') {
        const { level, access } = demoDashboard(role);

        return { level, access };
    }

    return undefined;
}
