/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { gsap } from 'gsap';
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import { pixelUnit } from '@/lib/landing/motion/pixel-unit';
import { selectAll } from '@/lib/landing/motion/select-all';

interface SetupIdleSpritesProps {
    root: HTMLElement;
    onCleanup: (cleanup: () => void) => void;
}

export function setupIdleSprites({ root, onCleanup }: SetupIdleSpritesProps): void {
    const bobs = selectAll(root, '[data-bob]');
    const blinkers = selectAll(root, '[data-blink]');
    let unit = pixelUnit(root);
    const measure = () => (unit = pixelUnit(root));

    const tick: gsap.TickerCallback = (time) => {
        bobs.forEach((el, i) => {
            const phase = parseFloat(el.dataset.bob || '0') || i;
            gsap.set(el, { y: Math.round(Math.sin(time * 1.4 + phase) * 1.4) * unit });
        });
        const closed = time % 3.6 < 0.14;
        blinkers.forEach((el) => (el.dataset.closed = String(closed)));
    };

    ScrollTrigger.addEventListener('refreshInit', measure);
    gsap.ticker.add(tick);
    onCleanup(() => {
        ScrollTrigger.removeEventListener('refreshInit', measure);
        gsap.ticker.remove(tick);
    });
}
