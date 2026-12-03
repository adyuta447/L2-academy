import 'server-only';
import { cookies } from 'next/headers';
import type { User } from '@/types';
import type { DashboardData } from '@/types/dashboard';
import type { AppNotification } from '@/types/notification';
import { demoLearn, demoLesson } from '@/lib/demo-learn';
import { demoMockTest, demoMockTests } from '@/lib/demo-mock-test';
import { demoPractice, demoPracticeSet } from '@/lib/demo-practice';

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
    const practiceLevels = demoPractice(null).levels;
    const inThreeMonths = new Date();
    inThreeMonths.setMonth(inThreeMonths.getMonth() + 3);

    return {
        level: 'B1',
        progress: { materials_done: learnLevels.reduce((sum, item) => sum + item.done, 0), materials_total: learnLevels.reduce((sum, item) => sum + item.total, 0), practices_done: practiceLevels.reduce((sum, item) => sum + item.done, 0), practices_total: practiceLevels.reduce((sum, item) => sum + item.total, 0), mock_tests_done: demoMockTests().tests.filter((test) => test.status === 'done').length },
        streak: { current: 12, longest: 30, activity: Array.from({ length: 140 }, (_, day) => (day % 9 === 0 ? 0 : (day * 7) % 4)) },
        access: { kind: 'subscription', plan: 'Pro D', ends_at: inThreeMonths.toISOString() },
        last_activity: { kind: 'material', id: 304, title: 'Main idea in short conversations', skill: 'listening', level: 'B1' },
        featured_posts: posts,
        admin: role === 'admin' ? { materials: 48, practice_sets: 30, mock_tests: 6, active_learners: 214 } : null,
    };
}

function demoNotifications(): AppNotification[] {
    const ago = (hours: number) => new Date(Date.now() - hours * 3_600_000).toISOString();

    return [
        { id: 4, title: 'Practice is waiting', body: 'No practice set yet today. Main idea in short talks is up next.', href: '/practice/305', created_at: ago(2), read: false },
        { id: 3, title: '12 day streak', body: 'Study anything today to keep your streak going.', href: '/dashboard', created_at: ago(5), read: false },
        { id: 2, title: 'Mock test 2 scored', body: 'Your estimated score is 513, around B1 level.', href: '/mock-test', created_at: ago(26), read: true },
        { id: 1, title: 'B1 lessons unlocked', body: 'Your pre-test placed you at B1. Your first lesson is ready.', href: '/learn', created_at: ago(72), read: true },
    ];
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
    if (path === '/api/practice') {
        return demoPractice(searchParams.get('level'));
    }
    const set = /^\/api\/practice\/(\d+)$/.exec(path);
    if (set) {
        return demoPracticeSet(Number(set[1]));
    }
    if (path === '/api/mock-tests') {
        return demoMockTests();
    }
    const mock = /^\/api\/mock-tests\/(\d+)$/.exec(path);
    if (mock) {
        return demoMockTest(Number(mock[1]));
    }
    if (path === '/api/notifications') {
        return { notifications: demoNotifications() };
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
