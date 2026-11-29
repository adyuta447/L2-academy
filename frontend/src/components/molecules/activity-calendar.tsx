/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { activityLevels } from '@/lib/landing/activity-levels';
import { cn } from '@/lib/utils';

const shade = ['rgb(37 99 235 / 0.1)', 'rgb(37 99 235 / 0.35)', 'rgb(37 99 235 / 0.65)', 'var(--royal)'];

interface ActivityCalendarProps {
    weeks?: number;
    mobileWeeks?: number;
    className?: string;
}

export function ActivityCalendar({ weeks = 20, mobileWeeks = 12, className }: ActivityCalendarProps) {
    const activity = activityLevels(weeks * 7);

    return (
        <div className={className}>
            <p className="l2-pixel text-l2-muted">
                Activity, last <span className="sm:hidden">{mobileWeeks}</span>
                <span className="max-sm:hidden">{weeks}</span> weeks
            </p>
            <div data-fill-grid className="mt-3 grid grid-flow-col grid-cols-[repeat(12,minmax(0,1fr))] grid-rows-7 gap-1 sm:grid-cols-[repeat(20,minmax(0,1fr))]">
                {activity.map((level, day) => (
                    <span key={day} className={cn('aspect-square', day < (weeks - mobileWeeks) * 7 && 'max-sm:hidden')} style={{ background: shade[level] }} />
                ))}
            </div>
        </div>
    );
}
