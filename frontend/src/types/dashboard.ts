export type CefrLevel = 'A1' | 'A2' | 'B1' | 'B2' | 'C1';

export type Skill = 'listening' | 'reading' | 'writing' | 'speaking';

export interface DashboardAction {
    label: string;
    href: string;
}

export interface LearningProgress {
    materials_done: number;
    materials_total: number;
    practices_done: number;
    practices_total: number;
    mock_tests_done: number;
}

export interface Streak {
    current: number;
    longest: number;
    activity: number[];
}

export type Feature = 'materials' | 'practice' | 'mock_test';

export type Access = { ends_at: string; coverage: Partial<Record<Feature, string>> } & (
    | { kind: 'subscription'; plan: string }
    | { kind: 'private_class'; class_name: string }
);

export interface LastActivity {
    kind: 'material' | 'practice' | 'mock_test';
    id: number;
    title: string;
    skill: Skill;
    level: CefrLevel;
}

export interface FeaturedPost {
    slug: string;
    title: string;
    excerpt: string;
    category: string;
    image: string;
    alt: string;
}

export interface AdminSummary {
    materials: number;
    practice_sets: number;
    mock_tests: number;
    active_learners: number;
    plans_ending_soon?: number;
    drafts?: number;
}

export interface AdminOverviewData {
    levels: Record<CefrLevel, number>;
}

export interface DashboardData {
    level: CefrLevel | null;
    progress: LearningProgress;
    streak: Streak;
    access: Access | null;
    last_activity: LastActivity | null;
    featured_posts: FeaturedPost[];
    admin: AdminSummary | null;
}
