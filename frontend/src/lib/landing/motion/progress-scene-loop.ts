/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { stepEase } from '@/lib/landing/motion/step-ease';
import { selectAll } from '@/lib/landing/motion/select-all';

interface ProgressSceneLoopProps {
    timeline: gsap.core.Timeline;
    scene: HTMLElement;
    unit: number;
}

export function progressSceneLoop({ timeline, scene }: ProgressSceneLoopProps): void {
    const bars = selectAll(scene, '[data-s3-bar]');
    const counts = selectAll(scene, '[data-s3-count]');
    timeline.set(bars, { clipPath: 'inset(0% 100% 0% 0%)' });
    counts.forEach((c) => (c.textContent = '0'));
    bars.forEach((bar, i) => {
        const counter = counts[i];
        const value = Number(counter?.dataset.s3Count ?? 0);
        const state = { v: 0 };
        timeline.to(bar, { clipPath: 'inset(0% 0% 0% 0%)', duration: 0.8, ease: stepEase(8) }, i * 0.25);
        timeline.to(state, { v: value, duration: 0.8, ease: stepEase(8), onUpdate: () => counter && (counter.textContent = String(Math.round(state.v))) }, i * 0.25);
    });
    timeline.to({}, { duration: 1.6 });
}
