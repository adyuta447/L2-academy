/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Container } from '@/components/atoms/container';
import { Pixel } from '@/components/atoms/pixel';
import { flag, learner, learnerCheer } from '@/components/atoms/pixel-art';
import { SectionHeading } from '@/components/molecules/section-heading';
import { journey } from '@/lib/landing/content';

export function Journey() {
    return (
        <section id="journey" aria-labelledby="journey-title" data-variant="language" className="border-y-2 border-l2-indigo bg-white py-24 lg:py-32">
            <Container>
                <SectionHeading id="journey-title" text={journey.heading} className="max-w-[15ch]" />

                <div className="mt-12 grid gap-x-[var(--gutter)] lg:mt-16 lg:grid-cols-12">
                    <div className="sticky top-[76px] z-10 -mx-[var(--gutter)] bg-white px-[var(--gutter)] py-3 lg:top-[calc(50svh-15rem)] lg:col-span-6 lg:mx-0 lg:self-start lg:px-0 lg:py-0">
                        <div
                            data-stage
                            data-state="0"
                            className="notch-2 px-grid relative h-[30svh] min-h-[220px] overflow-hidden bg-l2-alice [--ps:1.25] sm:[--ps:1.5] lg:aspect-[6/5] lg:h-auto lg:[--ps:2]"
                            role="img"
                            aria-label="Pixel illustration: four steps rising from left to right, with a learner climbing to a flag at the top."
                        >
                            {journey.steps.map((step, i) => (
                                <div
                                    key={step.title}
                                    data-step
                                    data-reached={i === 0}
                                    className="l2-step absolute bottom-0 flex flex-col items-center justify-end pb-[6%]"
                                    style={{ left: `${i * 25}%`, width: '25%', height: `${22 + i * 17}%` }}
                                >
                                    <span className="l2-step__label l2-pixel">{String(i + 1).padStart(2, '0')}</span>
                                </div>
                            ))}

                            <div className="absolute right-[7%]" style={{ bottom: '73%' }}>
                                <Pixel sprite={flag} />
                            </div>

                            <div data-climber data-pose="stand" className="absolute top-0 left-0 will-change-transform">
                                <Pixel sprite={learner} className="pose-stand" />
                                <Pixel sprite={learnerCheer} className="pose-cheer" />
                            </div>
                        </div>
                    </div>

                    <ol className="relative mt-6 lg:col-span-5 lg:col-start-8 lg:mt-0">
                        {journey.steps.map((step, i) => (
                            <li
                                key={step.title}
                                data-chapter
                                data-active={i === 0}
                                className="l2-chapter flex min-h-[46svh] flex-col justify-center py-10 pl-6 lg:min-h-[72svh] lg:pl-10"
                            >
                                <span className="l2-chapter__num l2-pixel notch inline-flex w-fit items-center gap-2 bg-l2-alice px-2.5 py-1.5 text-l2-indigo">
                                    Step {String(i + 1).padStart(2, '0')}
                                    <span className="[--ps:1]">
                                        <Pixel sprite={step.sprite} style={{ width: 20, height: 'auto' }} />
                                    </span>
                                </span>
                                <h3 className="l2-title mt-5 text-[length:var(--t-l)] font-extrabold">{step.title}</h3>
                                <p className="mt-4 max-w-[30rem] text-l2-muted">{step.text}</p>
                                <p className="l2-pixel mt-5 text-l2-purple">{step.tag}</p>
                            </li>
                        ))}
                    </ol>
                </div>
            </Container>
        </section>
    );
}
