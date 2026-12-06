import 'server-only';
import { cookies } from 'next/headers';
import type { User } from '@/types';
import type { AdminSummary, DashboardData } from '@/types/dashboard';
import type { AppNotification } from '@/types/notification';
import { demoAdminMaterial, demoAdminMaterials, demoLearn, demoLesson, demoLessonQuiz } from '@/lib/demo-learn';
import { demoAdminMockTest, demoAdminMockTests, demoMockTest, demoMockTests } from '@/lib/demo-mock-test';
import { demoAdminPracticeSet, demoAdminPracticeSets, demoPractice, demoPracticeSet } from '@/lib/demo-practice';
import { demoPreTest } from '@/lib/demo-pre-test';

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
    const practiceSets = demoPractice().sets.filter((set) => set.questions_count > 0);
    const inThreeMonths = new Date();
    inThreeMonths.setMonth(inThreeMonths.getMonth() + 3);

    return {
        level: 'B1',
        progress: { materials_done: learnLevels.reduce((sum, item) => sum + item.done, 0), materials_total: learnLevels.reduce((sum, item) => sum + item.total, 0), practices_done: practiceSets.filter((set) => set.attempted).length, practices_total: practiceSets.length, mock_tests_done: demoMockTests().tests.filter((test) => test.status === 'done').length },
        streak: { current: 12, longest: 30, activity: Array.from({ length: 140 }, (_, day) => (day % 9 === 0 ? 0 : (day * 7) % 4)) },
        access: { kind: 'subscription', plan: 'Pro D', ends_at: inThreeMonths.toISOString(), coverage: { materials: inThreeMonths.toISOString(), practice: inThreeMonths.toISOString(), mock_test: inThreeMonths.toISOString() } },
        last_activity: { kind: 'material', id: 304, title: 'Main idea in short conversations', skill: 'listening', level: 'B1' },
        featured_posts: posts,
        admin: role === 'admin' ? demoAdminSummary() : null,
    };
}

function demoAdminSummary(): AdminSummary {
    const lessons = demoAdminMaterials().materials;
    const mocks = demoAdminMockTests().items;
    const drafts = lessons.filter((item) => !item.published).length + mocks.filter((item) => !item.published).length;

    return {
        materials: lessons.length,
        practice_sets: demoAdminPracticeSets().sets.length,
        mock_tests: mocks.length,
        active_learners: 214,
        plans_ending_soon: 9,
        drafts,
    };
}

function demoNotifications(): AppNotification[] {
    const ago = (hours: number) => new Date(Date.now() - hours * 3_600_000).toISOString();

    return [
        { id: 4, title: 'Practice is waiting', body: 'No practice set yet today. Main idea in short talks is up next.', href: '/practice/4', created_at: ago(2), read: false },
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
    const lessonQuiz = /^\/api\/learn\/(\d+)\/quiz$/.exec(path);
    if (lessonQuiz) {
        return demoLessonQuiz(Number(lessonQuiz[1]));
    }
    if (path === '/api/pretest') {
        return demoPreTest();
    }
    if (path === '/api/practice') {
        return demoPractice();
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
    if (path.startsWith('/api/admin/')) {
        return role === 'admin' ? demoAdminGet(path) : undefined;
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

function demoAdminGet(path: string): unknown {
    if (path === '/api/admin/summary') {
        return { levels: { A1: 38, A2: 52, B1: 71, B2: 39, C1: 14 } };
    }
    if (path === '/api/admin/materials') {
        return demoAdminMaterials();
    }
    if (path === '/api/admin/practice-sets') {
        return demoAdminPracticeSets();
    }
    if (path === '/api/admin/mock-tests') {
        return demoAdminMockTests();
    }
    const [, kind, id] = /^\/api\/admin\/(materials|practice-sets|mock-tests)\/(\d+)$/.exec(path) ?? [];
    const find = { materials: demoAdminMaterial, 'practice-sets': demoAdminPracticeSet, 'mock-tests': demoAdminMockTest }[kind ?? ''];

    return find?.(Number(id));
}
