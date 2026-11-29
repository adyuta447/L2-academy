/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Container } from '@/components/atoms/container';
import { Pixel } from '@/components/atoms/pixel';
import { check } from '@/components/atoms/pixel-art';
import { SectionHeading } from '@/components/molecules/section-heading';
import { MockTestWindow } from '@/components/organisms/mock-test-window';
import { toefl } from '@/lib/landing/content';

export function Toefl() {
    return (
        <section id="toefl" aria-labelledby="toefl-title" data-variant="language" className="ground-dark bg-l2-indigo py-24 lg:py-36">
            <Container>
                <div className="grid gap-x-[var(--gutter)] gap-y-14 lg:grid-cols-12">
                    <div className="lg:col-span-6">
                        <SectionHeading id="toefl-title" text={toefl.heading} />
                        <p data-reveal="up" className="mt-8 max-w-[32rem] text-[length:var(--t-m)] text-l2-alice">
                            {toefl.lead}
                        </p>

                        <ul className="mt-12 grid gap-x-8 gap-y-6 sm:grid-cols-2">
                            {toefl.items.map((item) => (
                                <li key={item.title} className="flex gap-3">
                                    <span className="mt-1.5 shrink-0 text-l2-turquoise">
                                        <Pixel sprite={check} style={{ width: 16, height: 12 }} />
                                    </span>
                                    <span>
                                        <span className="l2-title block text-[1.0625rem]">{item.title}</span>
                                        <span className="mt-1 block text-[0.9375rem] text-[var(--muted)]">{item.text}</span>
                                    </span>
                                </li>
                            ))}
                        </ul>
                    </div>

                    <div className="lg:col-span-5 lg:col-start-8 lg:self-center">
                        <MockTestWindow sections={toefl.sections} idPrefix="toefl" />
                        <p className="mt-6 text-sm text-[var(--muted)]">Sample questions. Pick an answer to see the explanation.</p>
                    </div>
                </div>

                <p className="mt-16 max-w-[48rem] border-t border-[var(--line)] pt-6 text-sm text-[var(--muted)]">{toefl.disclaimer}</p>
            </Container>
        </section>
    );
}
