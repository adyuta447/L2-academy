/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Container } from '@/components/atoms/container';
import { Cta } from '@/components/atoms/cta';
import { Pixel } from '@/components/atoms/pixel';
import { flag, learnerCheer, sparkle } from '@/components/atoms/pixel-art';
import { PixelStop } from '@/components/atoms/pixel-stop';
import { cta } from '@/lib/landing/content';
import { sectionHref } from '@/lib/landing/section-href';
import type { LandingPage } from '@/types/landing';
import { dashboard, register } from '@/routes';

interface FinalCtaProps {
    signedIn: boolean;
    current: LandingPage;
}

export function FinalCta({ signedIn, current }: FinalCtaProps) {
    return (
        <section id="start" aria-labelledby="cta-title" className="ground-dark relative overflow-hidden bg-l2-royal py-24 lg:py-32">
            <Container className="relative grid gap-x-[var(--gutter)] gap-y-12 lg:grid-cols-12 lg:items-end">
                <div className="lg:col-span-8">
                    <h2 id="cta-title" data-split="lines" className="l2-display text-[length:var(--t-mega)]">
                        <PixelStop text={cta.heading} />
                    </h2>
                    <p data-reveal="up" className="mt-7 max-w-[32rem] text-lg text-white">
                        {cta.body}
                    </p>
                    <div data-reveal="up" className="mt-9 flex flex-wrap gap-4">
                        <Cta href={signedIn ? dashboard() : register()} variant="light" withArrow>
                            {signedIn ? 'Open dashboard' : 'Get started'}
                        </Cta>
                        <Cta href={sectionHref('programs', current)} variant="onroyal">
                            Explore learning programs
                        </Cta>
                    </div>
                </div>

                <div className="relative mx-auto h-[calc(var(--px)*72)] w-[min(100%,calc(var(--px)*84))] [--ps:2] lg:col-span-4 lg:mr-0" aria-hidden="true">
                    <div className="absolute bottom-0 left-0 h-[30%] w-1/3 border-t-[length:var(--px)] border-l2-turquoise bg-l2-indigo/60" />
                    <div className="absolute bottom-0 left-1/3 h-[38%] w-1/3 border-t-[length:var(--px)] border-l2-turquoise bg-l2-indigo/80" />
                    <div className="absolute right-0 bottom-0 h-[52%] w-1/3 border-t-[length:var(--px)] border-l2-turquoise bg-l2-indigo" />
                    <div className="absolute right-[10%] bottom-[52%]">
                        <Pixel sprite={flag} />
                    </div>
                    <span className="l2-pixel absolute right-[12%] bottom-[22%] text-white">C1</span>
                    <div data-bob="1.5" className="absolute bottom-[38%] left-[33.3%]">
                        <Pixel sprite={learnerCheer} />
                    </div>
                    <div data-bob="0.4" className="absolute top-0 left-[6%]">
                        <Pixel sprite={sparkle} />
                    </div>
                </div>
            </Container>
        </section>
    );
}
