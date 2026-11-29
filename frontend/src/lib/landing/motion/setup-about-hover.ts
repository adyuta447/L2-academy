/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { gsap } from 'gsap';
import { pixelUnit } from '@/lib/landing/motion/pixel-unit';
import { selectAll } from '@/lib/landing/motion/select-all';
import { stepEase } from '@/lib/landing/motion/step-ease';

interface SetupAboutHoverProps {
    root: HTMLElement;
    onCleanup: (cleanup: () => void) => void;
}

export function setupAboutHover({ root, onCleanup }: SetupAboutHoverProps): void {
    selectAll(root, '[data-about-point]').forEach((point) => {
        const flagIcon = point.querySelector<HTMLElement>('[data-about-flag]');
        const checkIcon = point.querySelector<HTMLElement>('.l2-about-point__check');
        const greet = () => {
            if (point.dataset.done === 'true' && checkIcon) {
                gsap.fromTo(checkIcon, { y: 0 }, { y: -pixelUnit(root) * 2, duration: 0.12, ease: stepEase(2), yoyo: true, repeat: 1, overwrite: true });
            } else if (flagIcon) {
                gsap.fromTo(flagIcon, { x: 0 }, { x: pixelUnit(root), duration: 0.08, ease: stepEase(1), yoyo: true, repeat: 3, overwrite: true });
            }
        };
        point.addEventListener('pointerenter', greet);
        onCleanup(() => point.removeEventListener('pointerenter', greet));
    });
}
