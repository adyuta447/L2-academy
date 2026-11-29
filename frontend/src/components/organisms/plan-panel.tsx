/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Cta } from '@/components/atoms/cta';
import { StatusTag } from '@/components/atoms/status-tag';
import { ProgressItem } from '@/components/molecules/progress-item';
import { formatDate, formatTimeLeft, plural } from '@/lib/dashboard/format';
import { learn, practice, programs } from '@/routes';
import type { Access, LearningProgress } from '@/types/dashboard';

interface PlanPanelProps {
    access: Access | null;
    progress: LearningProgress;
}

export function PlanPanel({ access, progress }: PlanPanelProps) {
    if (!access) {
        return (
            <section aria-labelledby="plan-title" className="notch-2 px-outline flex flex-col bg-white p-5 sm:p-6">
                <h2 id="plan-title" className="l2-pixel text-l2-muted">
                    Your plan
                </h2>
                <p className="l2-title mt-3 text-[length:var(--t-m)] font-extrabold">No active plan yet</p>
                <p className="mt-1 text-[0.9375rem] text-l2-muted">Pick a program to open lessons, practice sets and TOEFL ITP mock tests.</p>
                <Cta href={programs()} size="sm" withArrow className="mt-6 self-start">
                    See programs
                </Cta>
            </section>
        );
    }

    const isPrivateClass = access.kind === 'private_class';

    return (
        <section aria-labelledby="plan-title" className="notch-2 px-outline flex flex-col bg-white p-5 sm:p-6">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <h2 id="plan-title" className="l2-pixel text-l2-muted">
                    Your plan
                </h2>
                <StatusTag tone={isPrivateClass ? 'purple' : 'royal'}>{isPrivateClass ? access.class_name : access.plan}</StatusTag>
            </div>
            <p className="l2-title mt-3 text-[length:var(--t-m)] font-extrabold" suppressHydrationWarning>
                {formatTimeLeft(access.ends_at)}
            </p>
            <p className="mt-1 text-[0.9375rem] text-l2-muted">
                {isPrivateClass ? 'Practice sets and mock tests stay open until' : 'Active until'} {formatDate(access.ends_at)}.
            </p>

            {isPrivateClass ? (
                <p className="mt-6 text-[0.9375rem]">
                    {plural(progress.practices_done, 'practice set')} and {plural(progress.mock_tests_done, 'mock test')} done so far.
                </p>
            ) : (
                <ul aria-label="Still to finish" className="mt-6 flex flex-col gap-4">
                    <ProgressItem label="Lessons" done={progress.materials_done} total={progress.materials_total} href={learn()} />
                    <ProgressItem label="Practice sets" done={progress.practices_done} total={progress.practices_total} href={practice()} />
                </ul>
            )}
        </section>
    );
}
