'use client';

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { RefObject } from 'react';
import { Cta } from '@/components/atoms/cta';
import { NavLink } from '@/components/atoms/nav-link';
import { nav } from '@/lib/landing/content';
import type { LandingPage } from '@/types/landing';
import { login, register } from '@/routes';

interface MobileMenuProps {
    open: boolean;
    menuRef: RefObject<HTMLDivElement | null>;
    current: LandingPage;
    signedIn: boolean;
    onNavigate: () => void;
}

export function MobileMenu({ open, menuRef, current, signedIn, onNavigate }: MobileMenuProps) {
    return (
        <div
            id="l2-menu"
            ref={menuRef}
            data-open={open}
            className="l2-menu absolute inset-x-0 top-full h-[calc(100svh-72px)] overflow-y-auto bg-l2-indigo text-white lg:hidden"
        >
            <nav aria-label="Mobile" className="ground-dark px-[var(--gutter)] py-8">
                <ul className="flex flex-col">
                    {nav.map((item) => (
                        <li key={item.id} className="border-b border-white/15">
                            <NavLink item={item} current={current} className="l2-display flex items-baseline justify-between py-4 text-[2rem]" onClick={onNavigate} />
                        </li>
                    ))}
                </ul>
                {!signedIn && (
                    <div className="mt-8 flex flex-wrap gap-3">
                        <Cta href={register()} variant="light">
                            Get started
                        </Cta>
                        <Cta href={login()} variant="onroyal">
                            Login
                        </Cta>
                    </div>
                )}
            </nav>
        </div>
    );
}
