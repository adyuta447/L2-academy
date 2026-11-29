/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import { levels } from '@/lib/landing/content';
import { selectOne } from '@/lib/landing/motion/select-one';

const XP_BLOCKS = 20;

interface SetupXpBarProps {
    root: HTMLElement;
}

export function setupXpBar({ root }: SetupXpBarProps): void {
    const fill = selectOne(root, '[data-xp-fill]');
    const levelLabel = selectOne(root, '[data-xp-level]');

    ScrollTrigger.create({
        start: 0,
        end: 'max',
        onUpdate: (self) => {
            const blocks = Math.round(self.progress * XP_BLOCKS);

            if (fill) {
                fill.style.clipPath = `inset(0 ${100 - (blocks / XP_BLOCKS) * 100}% 0 0)`;
            }

            if (levelLabel) {
                levelLabel.textContent = levels[Math.min(levels.length - 1, Math.floor(self.progress * levels.length))];
            }
        },
    });
}
