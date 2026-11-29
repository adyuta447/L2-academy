/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { gsap } from 'gsap';
import { pixelUnit } from '@/lib/landing/motion/pixel-unit';
import { selectAll } from '@/lib/landing/motion/select-all';
import { stepEase } from '@/lib/landing/motion/step-ease';

interface SetupBlockRevealsProps {
    root: HTMLElement;
}

export function setupBlockReveals({ root }: SetupBlockRevealsProps): void {
    selectAll(root, '[data-reveal]').forEach((el) => {
        const delay = parseFloat(el.dataset.delay || '0');
        gsap.set(el, { visibility: 'visible' });
        const vars: gsap.TweenVars =
            el.dataset.reveal === 'pixel'
                ? { clipPath: 'inset(0% 0% 100% 0%)', duration: 0.7, ease: stepEase(8) }
                : { y: pixelUnit(root) * 6, autoAlpha: 0, duration: 1, ease: 'expo.out' };
        gsap.from(el, { ...vars, delay, scrollTrigger: { trigger: el, start: 'top 90%', once: true } });
    });
}
