/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { stepEase } from '@/lib/landing/motion/step-ease';
import { selectAll } from '@/lib/landing/motion/select-all';
import { selectOne } from '@/lib/landing/motion/select-one';

interface GuidedSceneLoopProps {
    timeline: gsap.core.Timeline;
    scene: HTMLElement;
    unit: number;
}

export function guidedSceneLoop({ timeline, scene, unit }: GuidedSceneLoopProps): void {
    const tiles = selectAll(scene, '[data-s0-tile]');
    const walker = selectOne(scene, '[data-s0-walker]');
    const track = selectOne(scene, '[data-s0-track]');

    if (!walker || !track) {
        return;
    }

    const xOf = (tile: HTMLElement) => track.offsetLeft + tile.offsetLeft + (tile.offsetWidth - walker.offsetWidth) / 2 - walker.offsetLeft;
    const yOf = (tile: HTMLElement) => tiles[0].offsetHeight - tile.offsetHeight;
    timeline.add(() => tiles.forEach((t, i) => (t.dataset.on = String(i === 0))));
    timeline.set(walker, { x: xOf(tiles[0]), y: 0 });
    tiles.slice(1, -1).forEach((tile) => {
        timeline.to(walker, { x: xOf(tile), y: yOf(tile) - unit * 8, duration: 0.22, ease: stepEase(3) }, '+=0.35');
        timeline.to(walker, { y: yOf(tile), duration: 0.16, ease: stepEase(2) });
        timeline.add(() => (tile.dataset.on = 'true'));
    });
    timeline.add(() => (tiles[tiles.length - 1].dataset.on = 'true'), '+=0.3');
    timeline.to({}, { duration: 0.9 });
}
