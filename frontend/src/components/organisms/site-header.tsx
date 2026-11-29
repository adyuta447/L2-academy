'use client';

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import Link from 'next/link';
import { Cta } from '@/components/atoms/cta';
import { NavLink } from '@/components/atoms/nav-link';
import { Wordmark } from '@/components/atoms/wordmark';
import { MobileMenu } from '@/components/molecules/mobile-menu';
import { XpBar } from '@/components/molecules/xp-bar';
import { useMobileMenu } from '@/hooks/use-mobile-menu';
import { levels, nav } from '@/lib/landing/content';
import type { LandingPage } from '@/types/landing';
import { dashboard, home, login, register } from '@/routes';

interface SiteHeaderProps {
    signedIn: boolean;
    current: LandingPage;
}

export function SiteHeader({ signedIn, current }: SiteHeaderProps) {
    const menu = useMobileMenu();

    return (
        <header className="sticky top-0 z-50 bg-white">
            <div className="mx-auto flex h-[72px] w-full max-w-[1360px] items-center gap-6 px-[var(--gutter)]">
                {current === 'home' ? (
                    <a href="#top" className="l2-logo shrink-0">
                        <Wordmark />
                    </a>
                ) : (
                    <Link prefetch href={home()} className="l2-logo shrink-0">
                        <Wordmark />
                    </Link>
                )}

                <nav aria-label="Main" className="ml-auto hidden lg:block">
                    <ul className="l2-title flex items-center gap-7 text-[0.9375rem] font-semibold">
                        {nav.map((item) => (
                            <li key={item.id}>
                                <NavLink item={item} current={current} className="l2-navlink" />
                            </li>
                        ))}
                    </ul>
                </nav>

                <div className="ml-auto flex items-center gap-3 lg:ml-4">
                    <span className="l2-pixel hidden w-[4.5rem] text-l2-royal xl:inline" aria-hidden="true">
                        LV <span data-xp-level>{levels[0]}</span>
                    </span>
                    {signedIn ? (
                        <Cta href={dashboard()} size="sm">
                            Dashboard
                        </Cta>
                    ) : (
                        <>
                            <Link prefetch href={login()} className="l2-navlink l2-title hidden text-[0.9375rem] font-semibold sm:inline">
                                Login
                            </Link>
                            <Cta href={register()} size="sm" className="hidden sm:inline-flex">
                                Get started
                            </Cta>
                        </>
                    )}
                    <button
                        ref={menu.buttonRef}
                        type="button"
                        className="l2-btn l2-btn--ghost l2-btn--sm notch lg:hidden"
                        aria-expanded={menu.open}
                        aria-controls="l2-menu"
                        onClick={menu.toggle}
                    >
                        {menu.open ? 'Close' : 'Menu'}
                    </button>
                </div>
            </div>

            <XpBar levels={levels} />

            <MobileMenu open={menu.open} menuRef={menu.menuRef} current={current} signedIn={signedIn} onNavigate={menu.close} />
        </header>
    );
}
