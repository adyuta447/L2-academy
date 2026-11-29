/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { LevelTrack } from '@/components/atoms/level-track';
import { book, chart, medal, pencil } from '@/components/atoms/pixel-art';
import { StatCard } from '@/components/molecules/stat-card';
import type { CefrLevel, LearningProgress } from '@/types/dashboard';

interface LearnerStatsProps {
    level: CefrLevel | null;
    progress: LearningProgress;
}

export function LearnerStats({ level, progress }: LearnerStatsProps) {
    return (
        <section aria-label="Your progress" className="grid grid-cols-2 gap-3 sm:gap-4 xl:grid-cols-4">
            <StatCard label="English level" value={level ?? 'Not placed'} sprite={chart} className="col-span-2 xl:col-span-1">
                <LevelTrack current={level} />
            </StatCard>
            <StatCard label="Lessons learned" value={progress.materials_done} note={`of ${progress.materials_total} lessons`} sprite={book} />
            <StatCard label="Practice sets done" value={progress.practices_done} note={`of ${progress.practices_total} sets`} sprite={pencil} />
            <StatCard label="Mock tests conquered" value={progress.mock_tests_done} note="TOEFL ITP mock tests" sprite={medal} className="col-span-2 xl:col-span-1" />
        </section>
    );
}
