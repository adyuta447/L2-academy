/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { activityLevels } from '@/lib/landing/activity-levels';
import { cn } from '@/lib/utils';

const shade = ['rgb(37 99 235 / 0.1)', 'rgb(37 99 235 / 0.35)', 'rgb(37 99 235 / 0.65)', 'var(--royal)'];

interface ActivityCalendarProps {
    weeks?: number;
    mobileWeeks?: number;
    levels?: number[];
    className?: string;
}

export function ActivityCalendar({ weeks = 20, mobileWeeks = 12, levels, className }: ActivityCalendarProps) {
    const days = weeks * 7;
    const activity = levels ? Array.from({ length: days }, (_, day) => Math.min(3, Math.max(0, levels[levels.length - days + day] ?? 0))) : activityLevels(days);

    return (
        <div className={className}>
            <p className="l2-pixel text-l2-muted">
                Activity, last <span className="sm:hidden">{mobileWeeks}</span>
                <span className="max-sm:hidden">{weeks}</span> weeks
            </p>
            <div data-fill-grid className="mt-3 grid grid-flow-col grid-cols-[repeat(12,minmax(0,1fr))] grid-rows-7 gap-1 sm:grid-cols-[repeat(20,minmax(0,1fr))]">
                {activity.map((level, day) => (
                    <span key={day} className={cn('aspect-square', day < (weeks - mobileWeeks) * 7 && 'max-sm:hidden')} style={{ backgroundColor: shade[level] }} />
                ))}
            </div>
        </div>
    );
}
