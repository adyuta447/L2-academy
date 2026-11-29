/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import Link from 'next/link';
import type { ReactNode } from 'react';
import { Pixel } from '@/components/atoms/pixel';
import { flag, learner, sparkle } from '@/components/atoms/pixel-art';
import { PixelStop } from '@/components/atoms/pixel-stop';
import { Wordmark } from '@/components/atoms/wordmark';
import { levels } from '@/lib/landing/content';
import '@/styles/landing.css';
import { home } from '@/routes';

interface AuthL2LayoutProps {
    children?: ReactNode;
    title?: string;
    description?: string;
}

export default function AuthL2Layout({ children, title, description }: AuthL2LayoutProps) {
    return (
        <div className="l2 l2-auth grid min-h-svh bg-l2-alice lg:grid-cols-2">
            <aside className="ground-dark relative hidden flex-col overflow-hidden bg-l2-royal p-12 lg:flex xl:p-16">
                <Link href={home()} className="l2-logo w-fit">
                    <Wordmark inverted />
                </Link>
                <p className="l2-display mt-16 max-w-[12ch] text-[length:var(--t-xl)] text-white">
                    <PixelStop text="Every level starts here." color="var(--turquoise)" />
                </p>
                <p className="mt-6 max-w-[26rem] text-l2-alice">Place your level, follow the path, and watch your English move from A1 to C1.</p>

                <div className="absolute inset-x-12 bottom-0 h-[38%] [--ps:1.6] xl:inset-x-16" aria-hidden="true">
                    {levels.map((level, i) => (
                        <div
                            key={level}
                            className="absolute bottom-0 flex items-end justify-center border-t-[length:var(--px)] border-l2-turquoise pb-4"
                            style={{ left: `${i * 20}%`, width: '20%', height: `${18 + i * 16}%`, background: `rgb(23 37 84 / ${0.45 + i * 0.13})` }}
                        >
                            <span className="l2-pixel text-white">{level}</span>
                        </div>
                    ))}
                    <div className="absolute bottom-[82%] left-[90%] -translate-x-1/2">
                        <Pixel sprite={flag} />
                    </div>
                    <div className="l2-in-pop absolute bottom-[18%] left-[10%] -translate-x-1/2" style={{ ['--d' as string]: '0.3s' }}>
                        <Pixel sprite={learner} />
                    </div>
                    <div className="absolute bottom-[70%] left-[42%]">
                        <Pixel sprite={sparkle} />
                    </div>
                </div>
            </aside>

            <main id="main" className="flex flex-col items-center justify-center px-[var(--gutter)] py-10">
                <Link href={home()} className="l2-logo mb-8 lg:hidden">
                    <Wordmark />
                </Link>
                <div className="notch-2 px-outline w-full max-w-md bg-white p-6 sm:p-10">
                    <h1 className="l2-title text-[length:var(--t-l)] leading-tight font-extrabold">{title}</h1>
                    {description && <p className="mt-2 text-[0.9375rem] text-l2-muted">{description}</p>}
                    <div className="mt-8">{children}</div>
                </div>
                <Link href={home()} className="l2-link mt-8 text-[0.9375rem]">
                    Back to home
                </Link>
            </main>
        </div>
    );
}
