/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { gsap } from 'gsap';
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import { buildSceneLoop } from '@/lib/landing/motion/build-scene-loop';
import { pixelUnit } from '@/lib/landing/motion/pixel-unit';
import { selectAll } from '@/lib/landing/motion/select-all';
import { selectOne } from '@/lib/landing/motion/select-one';
import { stepEase } from '@/lib/landing/motion/step-ease';

interface SetupAboutBoardProps {
    root: HTMLElement;
    reduced: boolean;
    onCleanup: (cleanup: () => void) => void;
}

export function setupAboutBoard({ root, reduced, onCleanup }: SetupAboutBoardProps): void {
    const points = selectAll(root, '[data-about-point]');
    const segments = selectAll(root, '[data-about-seg]');
    const count = selectOne(root, '[data-about-count]');
    const caption = selectOne(root, '[data-about-caption]');
    const scenes = selectAll(root, '[data-about-scene]');
    let activeScene = 0;
    let sceneLoop: gsap.core.Timeline | null = null;
    let doneNow = points.length;

    const showScene = (index: number) => {
        if (!scenes[index]) {
            return;
        }

        const changed = index !== activeScene;
        activeScene = index;
        scenes.forEach((scene, i) => (scene.dataset.active = String(i === index)));
        points.forEach((point, i) => (point.dataset.current = String(i === index)));

        if (caption) {
            const title = points[index].querySelector('.l2-title')?.textContent ?? '';
            caption.textContent = `${index + 1}/${scenes.length} · ${title}`;
        }

        if (reduced) {
            return;
        }

        if (changed || !sceneLoop) {
            sceneLoop?.kill();
            sceneLoop = buildSceneLoop({ scene: scenes[index], index, unit: pixelUnit(root) });
        }

        if (changed) {
            gsap.fromTo(scenes[index], { clipPath: 'inset(0% 0% 100% 0%)' }, { clipPath: 'inset(0% 0% 0% 0%)', duration: 0.42, ease: stepEase(7) });
        }
    };

    const setDone = (done: number) => {
        doneNow = done;
        points.forEach((point, i) => (point.dataset.done = String(i < done)));
        segments.forEach((segment, i) => (segment.dataset.done = String(i < done)));

        if (count) {
            count.textContent = String(done);
        }

        showScene(Math.min(done, scenes.length - 1));
    };

    const pointList = points[0]?.parentElement;
    points.forEach((point, i) => {
        const preview = () => showScene(i);
        point.addEventListener('pointerenter', preview);
        onCleanup(() => point.removeEventListener('pointerenter', preview));
    });

    if (pointList) {
        const back = () => showScene(Math.min(doneNow, scenes.length - 1));
        pointList.addEventListener('pointerleave', back);
        onCleanup(() => pointList.removeEventListener('pointerleave', back));
    }

    const board = selectOne(root, '[data-about-board]');

    if (!board || !points.length || reduced) {
        return;
    }

    setDone(0);
    const total = points.length;
    const fromProgress = (progress: number) => Math.min(total, Math.floor(progress * (total + 1)));
    const media = gsap.matchMedia();
    media.add('(min-width: 1024px)', () => {
        ScrollTrigger.create({
            trigger: board,
            start: 'top 96px',
            end: '+=160%',
            pin: true,
            invalidateOnRefresh: true,
            refreshPriority: 1,
            onUpdate: (self) => setDone(fromProgress(self.progress)),
        });
    });
    media.add('(max-width: 1023px)', () => {
        ScrollTrigger.create({
            trigger: pointList,
            start: 'top 70%',
            end: 'bottom 55%',
            onUpdate: (self) => setDone(fromProgress(self.progress)),
        });
    });
    ScrollTrigger.create({
        trigger: selectOne(root, '[data-about-stage]'),
        start: 'top bottom',
        end: 'bottom top',
        onToggle: (self) => (self.isActive ? sceneLoop?.play() : sceneLoop?.pause()),
    });
    onCleanup(() => {
        media.revert();
        sceneLoop?.kill();
    });
}
