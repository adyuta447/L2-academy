/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { gsap } from 'gsap';
import { SplitText } from 'gsap/SplitText';
import { selectAll } from '@/lib/landing/motion/select-all';

interface SetupLineRevealsProps {
    root: HTMLElement;
}

export function setupLineReveals({ root }: SetupLineRevealsProps): void {
    selectAll(root, '[data-split]').forEach((el) => {
        const state = { done: false };

        SplitText.create(el, {
            type: 'lines',
            mask: 'lines',
            autoSplit: true,
            linesClass: 'split-line',
            onSplit(self) {
                gsap.set(el, { visibility: 'visible' });

                if (state.done) {
                    return;
                }

                return gsap.from(self.lines, {
                    yPercent: 110,
                    duration: 1.15,
                    stagger: 0.09,
                    ease: 'expo.out',
                    onComplete: () => {
                        state.done = true;
                    },
                    scrollTrigger: { trigger: el, start: 'top 88%', once: true },
                });
            },
        });
    });
}
