/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Cta } from '@/components/atoms/cta';
import { ProgressBar } from '@/components/atoms/progress-bar';
import type { DashboardAction } from '@/types/dashboard';

interface NextUpCardProps {
    done: number;
    total: number;
    next?: DashboardAction & { title: string };
}

export function NextUpCard({ done, total, next }: NextUpCardProps) {
    return (
        <div className="notch-2 grid grid-cols-[minmax(0,1fr)_auto] items-end gap-x-4 gap-y-3 bg-l2-alice p-4 sm:grid-cols-[minmax(0,1fr)_minmax(0,18rem)_auto] sm:items-center sm:gap-x-6">
            <div className="col-span-2 min-w-0 sm:col-span-1">
                <p className="l2-pixel text-l2-royal">{next ? 'Up next' : 'Level complete'}</p>
                {next && <p className="mt-1 truncate font-semibold">{next.title}</p>}
            </div>
            <div className="grid gap-2">
                <p className="l2-pixel text-l2-muted">
                    {done} of {total} done
                </p>
                <ProgressBar value={total > 0 ? done / total : 0} className="bg-white" />
            </div>
            {next && (
                <Cta href={next.href} prefetch={false} size="sm" withArrow className="shrink-0">
                    {next.label}
                </Cta>
            )}
        </div>
    );
}
