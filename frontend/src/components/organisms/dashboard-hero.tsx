/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Cta } from '@/components/atoms/cta';
import { Pixel } from '@/components/atoms/pixel';
import { learner, sparkle } from '@/components/atoms/pixel-art';
import { PixelStop } from '@/components/atoms/pixel-stop';
import type { DashboardAction } from '@/types/dashboard';

interface DashboardHeroProps {
    name: string;
    eyebrow: string;
    lead: string;
    primary: DashboardAction;
    secondary?: DashboardAction;
}

export function DashboardHero({ name, eyebrow, lead, primary, secondary }: DashboardHeroProps) {
    const firstName = name.trim().split(/\s+/)[0] || name;

    return (
        <section aria-labelledby="dashboard-title" className="ground-dark notch-2 relative overflow-hidden bg-l2-royal px-5 py-8 sm:px-10 sm:py-10">
            <div className="relative z-10 max-w-[38rem]">
                <p className="l2-pixel text-l2-alice">{eyebrow}</p>
                <h1 id="dashboard-title" className="l2-display mt-3 text-[length:var(--t-l)] text-white">
                    <PixelStop text={`Hi, ${firstName}.`} color="var(--turquoise)" />
                </h1>
                <p className="mt-3 text-l2-alice">{lead}</p>
                <div className="mt-7 grid grid-cols-2 gap-3 sm:flex sm:flex-wrap">
                    <Cta href={primary.href} prefetch={false} variant="light" withArrow className="max-sm:px-3 max-sm:text-[0.9375rem] max-sm:[&_.l2-btn\_\_arrow]:hidden">
                        {primary.label}
                    </Cta>
                    {secondary && (
                        <Cta href={secondary.href} variant="onroyal" className="max-sm:px-3 max-sm:text-[0.9375rem]">
                            {secondary.label}
                        </Cta>
                    )}
                </div>
            </div>
            <div className="pointer-events-none absolute right-10 bottom-0 hidden [--ps:1.4] md:block lg:right-16" aria-hidden="true">
                <div className="absolute -top-10 -left-12">
                    <Pixel sprite={sparkle} />
                </div>
                <Pixel sprite={learner} />
            </div>
        </section>
    );
}
