/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import { selectAll } from '@/lib/landing/motion/select-all';

interface SetupNavCurrentProps {
    root: HTMLElement;
}

export function setupNavCurrent({ root }: SetupNavCurrentProps): void {
    selectAll(root, 'section[id]').forEach((section) => {
        ScrollTrigger.create({
            trigger: section,
            start: 'top 45%',
            end: 'bottom 45%',
            onToggle: (self) => {
                selectAll(root, `[data-nav="${section.id}"]`).forEach((link) => {
                    if (self.isActive) {
                        link.setAttribute('aria-current', 'location');
                    } else {
                        link.removeAttribute('aria-current');
                    }
                });
            },
        });
    });
}
