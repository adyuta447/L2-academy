/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import Link from 'next/link';
import { Pixel } from '@/components/atoms/pixel';
import { lock } from '@/components/atoms/pixel-art';
import { cn } from '@/lib/utils';
import type { CefrLevel } from '@/types/dashboard';
import type { LevelSummary } from '@/types/learn';

interface LevelTabsProps {
    levels: LevelSummary[];
    current: CefrLevel;
    href: (level: CefrLevel) => string;
}

export function LevelTabs({ levels, current, href }: LevelTabsProps) {
    return (
        <nav aria-label="Levels">
            <ul className="grid grid-cols-5 gap-2">
                {levels.map((item) => {
                    const active = item.level === current;

                    return (
                        <li key={item.level}>
                            <Link
                                href={href(item.level)}
                                scroll={false}
                                aria-current={active ? 'page' : undefined}
                                className={cn(
                                    'notch flex items-center justify-center gap-1.5 px-1 py-2 transition-colors sm:gap-2.5',
                                    active ? 'bg-l2-royal text-white shadow-[0_var(--px)_0_0_var(--ink)]' : 'bg-l2-alice text-l2-indigo hover:shadow-[inset_0_0_0_2px_var(--ink)]',
                                )}
                            >
                                <span className="l2-display text-[1rem] sm:text-[1.125rem]">{item.level}</span>
                                <span className={cn('l2-pixel flex h-3.5 items-center', active ? 'text-l2-alice' : 'text-l2-muted')}>
                                    {item.locked ? (
                                        <>
                                            <Pixel sprite={lock} style={{ width: 12, height: 12 }} />
                                            <span className="sr-only">Locked</span>
                                        </>
                                    ) : (
                                        `${item.done}/${item.total}`
                                    )}
                                </span>
                            </Link>
                        </li>
                    );
                })}
            </ul>
        </nav>
    );
}
