/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { stepEase } from '@/lib/landing/motion/step-ease';
import { selectAll } from '@/lib/landing/motion/select-all';
import { selectOne } from '@/lib/landing/motion/select-one';

interface ExamSceneLoopProps {
    timeline: gsap.core.Timeline;
    scene: HTMLElement;
    unit: number;
}

export function examSceneLoop({ timeline, scene, unit }: ExamSceneLoopProps): void {
    const dots = selectAll(scene, '[data-s4-dot]');
    const timer = selectOne(scene, '[data-s4-timer]');
    const medal = selectOne(scene, '[data-s4-medal]');
    const clock = { s: 25 * 60 };
    timeline.add(() => dots.forEach((d) => (d.dataset.on = 'false')));
    timeline.set(clock, { s: 25 * 60 });

    if (medal) {
        timeline.set(medal, { autoAlpha: 0, y: unit * 4 });
    }

    timeline.to(clock, {
        s: 25 * 60 - 14,
        duration: 2.2,
        ease: stepEase(14),
        onUpdate: () => timer && (timer.textContent = `${String(Math.floor(clock.s / 60)).padStart(2, '0')}:${String(Math.round(clock.s % 60)).padStart(2, '0')}`),
    });
    dots.forEach((dot, i) => timeline.add(() => (dot.dataset.on = 'true'), 0.3 + i * 0.32));

    if (medal) {
        timeline.to(medal, { autoAlpha: 1, y: 0, duration: 0.3, ease: stepEase(4) });
    }

    timeline.to({}, { duration: 1.4 });
}
