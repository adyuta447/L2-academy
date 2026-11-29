/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { gsap } from 'gsap';
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import { pixelUnit } from '@/lib/landing/motion/pixel-unit';
import { selectAll } from '@/lib/landing/motion/select-all';
import { selectOne } from '@/lib/landing/motion/select-one';
import { stepEase } from '@/lib/landing/motion/step-ease';

interface SetupJourneyClimbProps {
    root: HTMLElement;
    reduced: boolean;
    onCleanup: (cleanup: () => void) => void;
}

export function setupJourneyClimb({ root, reduced, onCleanup }: SetupJourneyClimbProps): void {
    const stage = selectOne(root, '[data-stage]');
    const climber = selectOne(root, '[data-climber]');
    const steps = selectAll(root, '[data-step]');
    const chapters = selectAll(root, '[data-chapter]');
    let current = -1;

    if (!stage || !climber || !steps.length) {
        return;
    }

    const place = (index: number, animate: boolean) => {
        const step = steps[index];

        if (!step) {
            return;
        }

        const x = step.offsetLeft + (step.offsetWidth - climber.offsetWidth) / 2;
        const y = step.offsetTop - climber.offsetHeight;
        const from = current;
        current = index;
        stage.dataset.state = String(index);
        steps.forEach((s, i) => (s.dataset.reached = String(i <= index)));
        chapters.forEach((c, i) => (c.dataset.active = String(i === index)));
        climber.dataset.pose = index === steps.length - 1 ? 'cheer' : 'stand';

        if (!animate || from === -1) {
            gsap.set(climber, { x, y });

            return;
        }

        const lift = pixelUnit(root) * 6;
        const midY = Math.min(y, gsap.getProperty(climber, 'y') as number) - lift;
        gsap.timeline({ overwrite: true })
            .to(climber, { x: (x + (gsap.getProperty(climber, 'x') as number)) / 2, y: midY, duration: 0.2, ease: stepEase(3) })
            .to(climber, { x, y, duration: 0.2, ease: stepEase(3) });
    };

    place(0, false);
    chapters.forEach((chapter, index) => {
        ScrollTrigger.create({
            trigger: chapter,
            start: 'top 60%',
            end: 'bottom 60%',
            onToggle: (self) => self.isActive && index !== current && place(index, !reduced),
        });
    });

    const onRefresh = () => place(Math.max(current, 0), false);
    ScrollTrigger.addEventListener('refresh', onRefresh);
    onCleanup(() => ScrollTrigger.removeEventListener('refresh', onRefresh));
}
