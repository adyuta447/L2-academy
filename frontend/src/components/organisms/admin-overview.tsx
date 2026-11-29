/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Cta } from '@/components/atoms/cta';
import { book, learner, medal, pencil } from '@/components/atoms/pixel-art';
import { PanelHeading } from '@/components/molecules/panel-heading';
import { StatCard } from '@/components/molecules/stat-card';
import { adminMaterialsCreate, adminMockTestsCreate, adminPracticeCreate } from '@/routes';
import type { AdminSummary } from '@/types/dashboard';

interface AdminOverviewProps {
    summary: AdminSummary;
}

const tasks = [
    { title: 'Lesson and quiz', text: 'Upload a lesson, then set the three quiz questions that close it.', label: 'Add lesson', href: adminMaterialsCreate() },
    { title: 'Practice set', text: 'Questions, answer keys, explanations and the A1 to C1 level mapping.', label: 'Add practice set', href: adminPracticeCreate() },
    { title: 'Mock test', text: 'A full TOEFL ITP mock with a time limit for every section.', label: 'Add mock test', href: adminMockTestsCreate() },
];

export function AdminOverview({ summary }: AdminOverviewProps) {
    return (
        <>
            <section aria-label="Content summary" className="grid grid-cols-2 gap-3 sm:gap-4 xl:grid-cols-4">
                <StatCard label="Lessons" value={summary.materials} note="With their quizzes" sprite={book} />
                <StatCard label="Practice sets" value={summary.practice_sets} note="Across all skills" sprite={pencil} />
                <StatCard label="Mock tests" value={summary.mock_tests} note="TOEFL ITP" sprite={medal} />
                <StatCard label="Active learners" value={summary.active_learners} note="With an active plan" sprite={learner} />
            </section>

            <section aria-labelledby="admin-tasks-title" className="flex flex-col gap-5">
                <PanelHeading id="admin-tasks-title" title="Add new content" text="New lessons, practice sets and mock tests show up for learners as soon as they are published." />
                <div className="grid gap-4 md:grid-cols-3">
                    {tasks.map((task) => (
                        <article key={task.title} className="notch-2 px-outline flex flex-col bg-white p-5 sm:p-6">
                            <h3 className="l2-title text-lg font-extrabold">{task.title}</h3>
                            <p className="mt-1 flex-1 text-[0.9375rem] text-l2-muted">{task.text}</p>
                            <Cta href={task.href} size="sm" withArrow className="mt-5 self-start">
                                {task.label}
                            </Cta>
                        </article>
                    ))}
                </div>
            </section>
        </>
    );
}
