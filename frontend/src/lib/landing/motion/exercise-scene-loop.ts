/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { stepEase } from '@/lib/landing/motion/step-ease';
import { selectOne } from '@/lib/landing/motion/select-one';

interface ExerciseSceneLoopProps {
    timeline: gsap.core.Timeline;
    scene: HTMLElement;
    unit: number;
}

export function exerciseSceneLoop({ timeline, scene }: ExerciseSceneLoopProps): void {
    const card = selectOne(scene, '[data-s2-card]');
    const cursor = selectOne(scene, '[data-s2-pointer]');
    const target = selectOne(scene, '[data-s2-option="0"]');
    const explain = selectOne(scene, '[data-s2-explain]');

    if (!card || !cursor || !target || !explain) {
        return;
    }

    const toX = target.offsetLeft + target.offsetWidth * 0.55;
    const toY = target.offsetTop + target.offsetHeight * 0.45;
    timeline.add(() => (target.dataset.picked = 'false'));
    timeline.set(cursor, { x: card.offsetWidth * 0.85, y: card.offsetHeight * 0.95 });
    timeline.set(explain, { clipPath: 'inset(0% 100% 0% 0%)' });
    timeline.to(cursor, { x: toX, y: toY, duration: 0.7, ease: stepEase(6) }, '+=0.3');
    timeline.to(cursor, { scale: 0.85, duration: 0.08, ease: stepEase(1), yoyo: true, repeat: 1 });
    timeline.add(() => (target.dataset.picked = 'true'));
    timeline.to(explain, { clipPath: 'inset(0% 0% 0% 0%)', duration: 0.6, ease: stepEase(10) }, '+=0.15');
    timeline.to({}, { duration: 1.6 });
}
