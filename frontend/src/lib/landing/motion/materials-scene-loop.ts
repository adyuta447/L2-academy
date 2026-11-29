/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { stepEase } from '@/lib/landing/motion/step-ease';
import { selectAll } from '@/lib/landing/motion/select-all';
import { selectOne } from '@/lib/landing/motion/select-one';

interface MaterialsSceneLoopProps {
    timeline: gsap.core.Timeline;
    scene: HTMLElement;
    unit: number;
}

export function materialsSceneLoop({ timeline, scene, unit }: MaterialsSceneLoopProps): void {
    const books = selectAll(scene, '[data-s1-book]');
    const play = selectOne(scene, '[data-s1-play]');
    timeline.set(books, { autoAlpha: 0, y: -unit * 14 });
    timeline.to(books, { autoAlpha: 1, y: 0, duration: 0.3, ease: stepEase(5), stagger: 0.35 });

    if (play) {
        timeline.to(play, { autoAlpha: 0.25, duration: 0.18, ease: stepEase(1), yoyo: true, repeat: 3 }, '<');
    }

    timeline.to({}, { duration: 1.4 });
    timeline.to(books, { autoAlpha: 0, duration: 0.2, ease: stepEase(2) });
}
