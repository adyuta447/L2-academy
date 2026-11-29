/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { ReactNode } from 'react';
import { PixelStop } from '@/components/atoms/pixel-stop';
import { PixelTag } from '@/components/atoms/pixel-tag';
import { HeroWorld } from '@/components/organisms/hero-world';
import { delayStyle } from '@/lib/landing/delay-style';

interface PageHeroProps {
    titleId: string;
    tag: string;
    lines: readonly string[];
    stopColors: readonly string[];
    fit: number;
    body: string;
    children?: ReactNode;
    figureLabel: string;
    figure: ReactNode;
    sky: string;
    backdrop: ReactNode;
}

export function PageHero({ titleId, tag, lines, stopColors, fit, body, children, figureLabel, figure, sky, backdrop }: PageHeroProps) {
    return (
        <HeroWorld labelledBy={titleId} sky={sky} backdrop={backdrop}>
            <div className="@container self-center pt-12 lg:col-span-7 lg:pt-14 lg:pb-[calc(var(--ground)+3rem)]">
                <PixelTag className="l2-in-up bg-white text-l2-royal">{tag}</PixelTag>
                <h1 id={titleId} className="l2-display mt-6 -ml-[0.04em]" style={{ fontSize: `min(var(--t-mega), ${fit}cqi)` }}>
                    {lines.map((line, i) => (
                        <span key={line} className="-mb-[0.08em] block overflow-hidden pb-[0.08em]">
                            <span className="l2-in-line block whitespace-nowrap" style={delayStyle(0.05 + i * 0.09)}>
                                <PixelStop text={line} color={stopColors[i % stopColors.length]} />
                            </span>
                        </span>
                    ))}
                </h1>
                <p className="mt-7 max-w-[34rem] text-[1.0625rem] text-l2-muted lg:text-lg">{body}</p>
                {children}
            </div>

            <figure
                style={delayStyle(0.15)}
                className="l2-in-up relative mb-[var(--ground)] aspect-[5/5] w-full self-end [--ps:1.2] sm:[--ps:1.5] lg:col-span-5 lg:[--ps:1.4] xl:[--ps:1.6]"
                role="img"
                aria-label={figureLabel}
            >
                {figure}
            </figure>
        </HeroWorld>
    );
}
