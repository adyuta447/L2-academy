'use client';

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Container } from '@/components/atoms/container';
import { FaqItem } from '@/components/molecules/faq-item';
import { SectionHeading } from '@/components/molecules/section-heading';
import { useAccordion } from '@/hooks/use-accordion';
import { faq } from '@/lib/landing/content';

export function Faq() {
    const { isOpen, toggle } = useAccordion({ initial: 0 });

    return (
        <section id="faq" aria-labelledby="faq-title" className="py-24 lg:py-32">
            <Container className="grid gap-x-[var(--gutter)] gap-y-10 lg:grid-cols-12">
                <div className="lg:col-span-4">
                    <SectionHeading id="faq-title" text={faq.heading} className="text-[length:clamp(2.1rem,1rem+2.9vw,3.5rem)] lg:sticky lg:top-28" />
                </div>

                <ul className="border-t-2 border-l2-indigo lg:col-span-8">
                    {faq.items.map((item, i) => (
                        <FaqItem key={item.q} index={i} question={item.q} answer={item.a} open={isOpen(i)} onToggle={() => toggle(i)} />
                    ))}
                </ul>
            </Container>
        </section>
    );
}
