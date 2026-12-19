'use client';

import { AdminOverview } from '@/components/organisms/admin-overview';
import { DashboardHero } from '@/components/organisms/dashboard-hero';
import { FeaturedPosts } from '@/components/organisms/featured-posts';
import { LearnerStats } from '@/components/organisms/learner-stats';
import { PlanPanel } from '@/components/organisms/plan-panel';
import { StreakPanel } from '@/components/organisms/streak-panel';
import { AppPage } from '@/components/templates/app-page';
import { useUser } from '@/hooks/use-user';
import { nextStep } from '@/lib/dashboard/next-step';
import { can } from '@/lib/permissions';
import { adminMaterials, adminMaterialsCreate, practice, tryoutIndex } from '@/routes';
import type { AdminOverviewData, DashboardData } from '@/types/dashboard';

const emptyProgress = { materials_done: 0, materials_total: 0, practices_done: 0, practices_total: 0, mock_tests_done: 0 };

export default function Dashboard({
    level = null,
    progress = emptyProgress,
    streak = { current: 0, longest: 0, activity: [] },
    access = null,
    last_activity = null,
    featured_posts = [],
    admin = null,
    overview = null,
}: Partial<DashboardData> & { overview?: AdminOverviewData | null }) {
    const user = useUser();
    const step = nextStep(level, last_activity);

    return (
        <AppPage innerClassName="flex flex-col gap-10">
            {can(user, 'manage-content') && admin ? (
                <>
                    <DashboardHero
                        name={user.name}
                        eyebrow="Admin"
                        lead="Keep lessons, practice sets and mock tests fresh. Learners see new content as soon as it is published."
                        primary={{ label: 'Add lesson', href: adminMaterialsCreate() }}
                        secondary={{ label: 'Lessons', href: adminMaterials() }}
                    />
                    <AdminOverview summary={admin} levelCounts={overview?.levels} />
                </>
            ) : (
                <>
                    <DashboardHero
                        name={user.name}
                        eyebrow={step.eyebrow}
                        lead={step.lead}
                        primary={step.action}
                        secondary={level ? { label: access ? 'Mock test' : 'Practice', href: access ? tryoutIndex() : practice() } : undefined}
                    />
                    <LearnerStats level={level} progress={progress} />
                    <div className="grid gap-4 lg:grid-cols-[minmax(0,1.6fr)_minmax(0,1fr)]">
                        <StreakPanel streak={streak} />
                        <PlanPanel access={access} progress={progress} />
                    </div>
                    <FeaturedPosts posts={featured_posts} />
                </>
            )}
        </AppPage>
    );
}
