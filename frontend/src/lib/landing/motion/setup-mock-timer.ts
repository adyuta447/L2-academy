/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { gsap } from 'gsap';
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import { selectOne } from '@/lib/landing/motion/select-one';

const START = 34 * 60 + 12;

interface SetupMockTimerProps {
    root: HTMLElement;
    onCleanup: (cleanup: () => void) => void;
}

export function setupMockTimer({ root, onCleanup }: SetupMockTimerProps): void {
    const timer = selectOne(root, '[data-timer]');
    const section = selectOne(root, '#toefl');

    if (!timer || !section) {
        return;
    }

    let visible = false;
    let remaining = START;
    let lastSecond = 0;
    ScrollTrigger.create({ trigger: section, start: 'top bottom', end: 'bottom top', onToggle: (s) => (visible = s.isActive) });

    const tick: gsap.TickerCallback = (time) => {
        if (!visible || Math.floor(time) === lastSecond) {
            return;
        }

        lastSecond = Math.floor(time);
        remaining = remaining > 0 ? remaining - 1 : START;
        timer.textContent = `${String(Math.floor(remaining / 60)).padStart(2, '0')}:${String(remaining % 60).padStart(2, '0')}`;
    };

    gsap.ticker.add(tick);
    onCleanup(() => gsap.ticker.remove(tick));
}
