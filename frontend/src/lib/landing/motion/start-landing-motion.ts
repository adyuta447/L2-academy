/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { gsap } from 'gsap';
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import { SplitText } from 'gsap/SplitText';
import Lenis from 'lenis';
import { setupAboutBoard } from '@/lib/landing/motion/setup-about-board';
import { setupAboutHover } from '@/lib/landing/motion/setup-about-hover';
import { setupBlockReveals } from '@/lib/landing/motion/setup-block-reveals';
import { setupFills } from '@/lib/landing/motion/setup-fills';
import { setupHeroLean } from '@/lib/landing/motion/setup-hero-lean';
import { setupIdleSprites } from '@/lib/landing/motion/setup-idle-sprites';
import { setupJourneyClimb } from '@/lib/landing/motion/setup-journey-climb';
import { setupLineReveals } from '@/lib/landing/motion/setup-line-reveals';
import { setupMockTimer } from '@/lib/landing/motion/setup-mock-timer';
import { setupMotivationPath } from '@/lib/landing/motion/setup-motivation-path';
import { setupNavCurrent } from '@/lib/landing/motion/setup-nav-current';
import { setupXpBar } from '@/lib/landing/motion/setup-xp-bar';
import { scrollControl } from '@/lib/landing/scroll-control';

gsap.registerPlugin(ScrollTrigger, SplitText);

const HEADER_OFFSET = -76;

export function startLandingMotion(root: HTMLElement): () => void {
    const reduced = matchMedia('(prefers-reduced-motion: reduce)').matches;
    const cleanups: (() => void)[] = [];
    const onCleanup = (cleanup: () => void) => cleanups.push(cleanup);
    let lenis: Lenis | null = null;

    if (!reduced) {
        root.classList.add('motion');
        lenis = new Lenis({ lerp: 0.11, anchors: { offset: HEADER_OFFSET } });
        lenis.on('scroll', ScrollTrigger.update);
        scrollControl.stop = () => lenis?.stop();
        scrollControl.start = () => lenis?.start();
    }

    const raf = (time: number) => lenis?.raf(time * 1000);
    gsap.ticker.add(raf);
    gsap.ticker.lagSmoothing(0);

    const ctx = gsap.context(() => {
        setupXpBar({ root });
        setupNavCurrent({ root });
        setupJourneyClimb({ root, reduced, onCleanup });
        setupMotivationPath({ root, reduced, onCleanup });
        setupAboutBoard({ root, reduced, onCleanup });

        if (reduced) {
            return;
        }

        setupAboutHover({ root, onCleanup });
        setupLineReveals({ root });
        setupBlockReveals({ root });
        setupFills({ root });
        setupHeroLean({ root, onCleanup });
        setupIdleSprites({ root, onCleanup });
        setupMockTimer({ root, onCleanup });
    }, root);

    document.fonts?.ready.then(() => ScrollTrigger.refresh());

    return () => {
        cleanups.forEach((cleanup) => cleanup());
        gsap.ticker.remove(raf);
        ctx.revert();
        lenis?.destroy();
        scrollControl.stop = () => {};
        scrollControl.start = () => {};
        root.classList.remove('motion');
    };
}
