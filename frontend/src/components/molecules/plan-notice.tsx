/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Cta } from '@/components/atoms/cta';
import { programs } from '@/routes';

export function PlanNotice({ children }: { children: string }) {
    return (
        <div className="notch-2 flex flex-wrap items-center justify-between gap-3 bg-l2-alice px-4 py-3">
            <p className="text-[0.9375rem]">{children}</p>
            <Cta href={programs()} size="sm" withArrow>
                See programs
            </Cta>
        </div>
    );
}
