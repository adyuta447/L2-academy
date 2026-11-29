/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Cta } from '@/components/atoms/cta';
import { Pixel } from '@/components/atoms/pixel';
import { check } from '@/components/atoms/pixel-art';
import { PixelStop } from '@/components/atoms/pixel-stop';
import { Clouds } from '@/components/molecules/clouds';
import { StudyScene } from '@/components/molecules/study-scene';
import { HeroWorld } from '@/components/organisms/hero-world';
import { hero } from '@/lib/landing/content';
import { delayStyle } from '@/lib/landing/delay-style';
import { dashboard, register } from '@/routes';

const stopColors = ['var(--purple)', 'var(--turquoise)'];

interface HeroProps {
    signedIn: boolean;
}

export function Hero({ signedIn }: HeroProps) {
    return (
        <HeroWorld labelledBy="hero-title" sky="bg-l2-alice" backdrop={<Clouds />}>
            <div className="@container self-center pt-12 lg:col-span-7 lg:pt-14 lg:pb-[calc(var(--ground)+3rem)]">
                <h1 id="hero-title" className="l2-display -ml-[0.04em] text-[length:min(var(--t-mega),12cqi)]">
                    {hero.lines.map((line, i) => (
                        <span key={line} className="-mb-[0.08em] block overflow-hidden pb-[0.08em]">
                            <span className="l2-in-line block whitespace-nowrap" style={delayStyle(0.05 + i * 0.09)}>
                                <PixelStop text={line} color={stopColors[i]} />
                            </span>
                        </span>
                    ))}
                </h1>

                <p className="mt-7 max-w-[34rem] text-[1.0625rem] text-l2-muted lg:text-lg">{hero.body}</p>

                <div style={delayStyle(0.5)} className="l2-in-up mt-9 grid grid-cols-2 gap-3 sm:flex sm:flex-wrap sm:gap-4">
                    <Cta href={signedIn ? dashboard() : register()} withArrow className="max-sm:px-3 max-sm:text-[0.9375rem]">
                        Start learning
                    </Cta>
                    <Cta href="#programs" variant="ghost" className="max-sm:px-3 max-sm:text-[0.9375rem]">
                        Explore programs
                    </Cta>
                </div>

                <ul style={delayStyle(0.6)} className="l2-in-up mt-10 flex flex-wrap gap-x-6 gap-y-3" aria-label="What you get">
                    {hero.chips.map((chip) => (
                        <li key={chip} className="l2-pixel flex items-center gap-2 text-l2-indigo">
                            <Pixel sprite={check} style={{ width: 16, height: 12 }} />
                            {chip}
                        </li>
                    ))}
                </ul>
            </div>

            <figure
                style={delayStyle(0.15)}
                className="l2-in-up relative mb-[var(--ground)] aspect-[5/5.6] w-full self-end [--ps:1.6] sm:[--ps:2] lg:col-span-5"
                role="img"
                aria-label="Pixel illustration: a learner stands beside a computer showing a reading lesson, with books, headphones, a triangle and stars floating in the sky above."
            >
                <StudyScene />
            </figure>
        </HeroWorld>
    );
}
