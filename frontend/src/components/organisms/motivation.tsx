/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Container } from '@/components/atoms/container';
import { Pixel } from '@/components/atoms/pixel';
import { SectionHeading } from '@/components/molecules/section-heading';
import { motivation } from '@/lib/landing/content';

export function Motivation() {
    const total = motivation.stops.length;

    return (
        <section
            id="motivation"
            aria-labelledby="motivation-title"
            className="overflow-clip py-24 lg:flex lg:min-h-svh lg:flex-col lg:justify-center lg:pt-[calc(76px+2.5rem)] lg:pb-16"
        >
            <Container>
                <div className="grid gap-x-[var(--gutter)] gap-y-6 lg:grid-cols-12 lg:items-end">
                    <SectionHeading id="motivation-title" text={motivation.heading} className="lg:col-span-7" />
                    <p data-reveal="up" className="max-w-[30rem] text-[length:var(--t-m)] text-l2-muted lg:col-span-5 lg:col-start-8">
                        {motivation.lead}
                    </p>
                </div>

                <div className="mt-16 lg:mt-20">
                    <ol data-steps className="l2-steps">
                        {motivation.stops.map((stop, i) => (
                            <li key={stop.title} data-stop data-on="true" className="l2-stop-node relative flex gap-6 lg:flex-col lg:gap-8">
                                {i < total - 1 && (
                                    <span className="l2-steps__seg" aria-hidden="true">
                                        <span data-step-fill className="l2-steps__fill" />
                                    </span>
                                )}
                                <span className="l2-stop-node__tile notch relative z-10 grid size-[var(--tile)] shrink-0 place-items-center bg-l2-alice px-shadow transition-colors duration-200 [--ps:1.6] lg:[--ps:2]">
                                    <Pixel sprite={stop.sprite} />
                                </span>
                                <span className="pt-2 lg:pt-0">
                                    <span className="l2-pixel block text-l2-royal">
                                        {String(i + 1).padStart(2, '0')}/{String(total).padStart(2, '0')}
                                    </span>
                                    <span className="l2-title mt-2 block text-2xl font-extrabold lg:text-[2rem] lg:leading-tight">{stop.title}</span>
                                    <span className="mt-3 block max-w-[22rem] text-[1.0625rem] text-l2-muted lg:text-lg">{stop.text}</span>
                                </span>
                            </li>
                        ))}
                    </ol>
                </div>
            </Container>
        </section>
    );
}
