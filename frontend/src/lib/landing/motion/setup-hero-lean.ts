/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { gsap } from 'gsap';
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import { pixelUnit } from '@/lib/landing/motion/pixel-unit';
import { selectAll } from '@/lib/landing/motion/select-all';
import { selectOne } from '@/lib/landing/motion/select-one';

interface SetupHeroLeanProps {
    root: HTMLElement;
    onCleanup: (cleanup: () => void) => void;
}

export function setupHeroLean({ root, onCleanup }: SetupHeroLeanProps): void {
    const hero = selectOne(root, '#top');
    const layers = selectAll(root, '#top [data-depth]');

    if (!hero || !layers.length || !matchMedia('(pointer: fine)').matches) {
        return;
    }

    const lean = { x: 0, y: 0, toX: 0, toY: 0, active: false };
    let unit = pixelUnit(root);
    const measure = () => (unit = pixelUnit(root));
    ScrollTrigger.create({ trigger: hero, start: 'top bottom', end: 'bottom top', onToggle: (s) => (lean.active = s.isActive) });

    const follow = (event: PointerEvent) => {
        const box = hero.getBoundingClientRect();
        lean.toX = (event.clientX - box.left) / box.width - 0.5;
        lean.toY = (event.clientY - box.top) / box.height - 0.5;
    };
    const settle = () => {
        lean.toX = 0;
        lean.toY = 0;
    };
    const tick = () => {
        if (!lean.active) {
            return;
        }

        lean.x += (lean.toX - lean.x) * 0.06;
        lean.y += (lean.toY - lean.y) * 0.06;
        layers.forEach((layer) => {
            const depth = parseFloat(layer.dataset.depth || '0');
            gsap.set(layer, { x: Math.round(-lean.x * depth * 10) * unit, y: Math.round(-lean.y * depth * 6) * unit });
        });
    };

    hero.addEventListener('pointermove', follow);
    hero.addEventListener('pointerleave', settle);
    ScrollTrigger.addEventListener('refreshInit', measure);
    gsap.ticker.add(tick);
    onCleanup(() => {
        hero.removeEventListener('pointermove', follow);
        hero.removeEventListener('pointerleave', settle);
        ScrollTrigger.removeEventListener('refreshInit', measure);
        gsap.ticker.remove(tick);
    });
}
