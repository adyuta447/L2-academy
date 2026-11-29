/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { gsap } from 'gsap';
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import { selectAll } from '@/lib/landing/motion/select-all';
import { selectOne } from '@/lib/landing/motion/select-one';

interface SetupMotivationPathProps {
    root: HTMLElement;
    reduced: boolean;
    onCleanup: (cleanup: () => void) => void;
}

export function setupMotivationPath({ root, reduced, onCleanup }: SetupMotivationPathProps): void {
    const stops = selectAll(root, '[data-stop]');
    const stepFills = selectAll(root, '[data-step-fill]');
    const track = selectOne(root, '[data-steps]');
    const section = selectOne(root, '#motivation');

    if (!stops.length || !track || !section) {
        return;
    }

    const segments = stops.length - 1;
    const paint = (progress: number) => {
        const reached = progress * segments;
        const sideways = matchMedia('(min-width: 1024px)').matches;
        stops.forEach((stop, i) => (stop.dataset.on = String(i <= reached + 0.02)));
        stepFills.forEach((fill, i) => {
            const rest = 100 - (Math.round(Math.min(1, Math.max(0, reached - i)) * 12) / 12) * 100;
            fill.style.clipPath = sideways ? `inset(0 ${rest}% 0 0)` : `inset(0 0 ${rest}% 0)`;
        });
    };

    if (reduced) {
        paint(1);

        return;
    }

    const media = gsap.matchMedia();
    media.add('(min-width: 1024px)', () => {
        const distance = () => Math.max(0, track.scrollWidth - (track.parentElement?.clientWidth ?? 0));
        gsap.to(track, {
            x: () => -distance(),
            ease: 'none',
            scrollTrigger: {
                trigger: section,
                start: 'top top',
                end: () => `+=${Math.max(distance() * 1.4, innerHeight * 0.8)}`,
                pin: true,
                scrub: 0.6,
                invalidateOnRefresh: true,
                refreshPriority: 1,
                onUpdate: (self) => paint(self.progress),
                onRefresh: (self) => paint(self.progress),
            },
        });
    });
    media.add('(max-width: 1023px)', () => {
        ScrollTrigger.create({
            trigger: track,
            start: 'top 70%',
            end: 'bottom 55%',
            onUpdate: (self) => paint(self.progress),
            onRefresh: (self) => paint(self.progress),
        });
    });
    onCleanup(() => media.revert());
}
