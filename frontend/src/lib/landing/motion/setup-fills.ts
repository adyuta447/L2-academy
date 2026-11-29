/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { gsap } from 'gsap';
import { selectAll } from '@/lib/landing/motion/select-all';
import { stepEase } from '@/lib/landing/motion/step-ease';

interface SetupFillsProps {
    root: HTMLElement;
}

export function setupFills({ root }: SetupFillsProps): void {
    selectAll(root, '[data-fill-bar]').forEach((bar) => {
        gsap.from(bar, {
            clipPath: 'inset(0 100% 0 0)',
            duration: 0.8,
            ease: stepEase(10),
            scrollTrigger: { trigger: bar, start: 'top 92%', once: true },
        });
    });
    selectAll(root, '[data-fill-grid]').forEach((grid) => {
        gsap.from(grid.children, {
            autoAlpha: 0,
            duration: 0.01,
            stagger: { amount: 0.9, from: 'start' },
            scrollTrigger: { trigger: grid, start: 'top 90%', once: true },
        });
    });
}
