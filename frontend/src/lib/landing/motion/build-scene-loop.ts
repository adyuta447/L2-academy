/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { gsap } from 'gsap';
import { examSceneLoop } from '@/lib/landing/motion/exam-scene-loop';
import { exerciseSceneLoop } from '@/lib/landing/motion/exercise-scene-loop';
import { guidedSceneLoop } from '@/lib/landing/motion/guided-scene-loop';
import { materialsSceneLoop } from '@/lib/landing/motion/materials-scene-loop';
import { progressSceneLoop } from '@/lib/landing/motion/progress-scene-loop';

const loops = [guidedSceneLoop, materialsSceneLoop, exerciseSceneLoop, progressSceneLoop, examSceneLoop];

interface BuildSceneLoopProps {
    scene: HTMLElement;
    index: number;
    unit: number;
}

export function buildSceneLoop({ scene, index, unit }: BuildSceneLoopProps): gsap.core.Timeline {
    const timeline = gsap.timeline({ repeat: -1, repeatDelay: 0.8 });
    loops[index]?.({ timeline, scene, unit });

    return timeline;
}
