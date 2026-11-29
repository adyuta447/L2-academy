/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Pixel } from '@/components/atoms/pixel';
import { flame } from '@/components/atoms/pixel-art';
import { ActivityCalendar } from '@/components/molecules/activity-calendar';
import { plural } from '@/lib/dashboard/format';
import type { Streak } from '@/types/dashboard';

interface StreakPanelProps {
    streak: Streak;
}

export function StreakPanel({ streak }: StreakPanelProps) {
    return (
        <section aria-labelledby="streak-title" className="notch-2 px-outline flex flex-col bg-white p-5 sm:p-6">
            <div className="flex items-start justify-between gap-4">
                <div>
                    <h2 id="streak-title" className="l2-pixel text-l2-muted">
                        Streak
                    </h2>
                    <p className="l2-title mt-3 text-[length:var(--t-l)] font-extrabold">{plural(streak.current, 'day')}</p>
                    <p className="mt-1 text-[0.9375rem] text-l2-muted">
                        {streak.current > 0 ? 'Study today to keep it going.' : 'Finish one lesson today to start a new streak.'}{streak.longest > 0 && ` Longest: ${plural(streak.longest, 'day')}.`}
                    </p>
                </div>
                <Pixel sprite={flame} scale={0.9} />
            </div>
            <ActivityCalendar levels={streak.activity} className="mt-6" />
        </section>
    );
}
