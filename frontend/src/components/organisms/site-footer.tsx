/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import Link from "next/link";
import { Container } from "@/components/atoms/container";
import { NavLink } from "@/components/atoms/nav-link";
import { Wordmark } from "@/components/atoms/wordmark";
import { nav, site } from "@/lib/landing/content";
import { sectionHref } from "@/lib/landing/section-href";
import type { LandingPage } from "@/types/landing";
import { blog, login, register } from '@/routes';

interface SiteFooterProps {
    current: LandingPage;
}

export function SiteFooter({ current }: SiteFooterProps) {
    return (
        <footer className="ground-dark bg-l2-indigo pt-20 pb-10">
            <Container>
                <div className="grid gap-x-[var(--gutter)] gap-y-12 lg:grid-cols-12">
                    <div className="lg:col-span-5">
                        <Wordmark inverted />
                        <p className="mt-6 max-w-[26rem] text-l2-alice">
                            {site.description}
                        </p>
                    </div>
                    <nav
                        aria-label="Footer"
                        className="grid grid-cols-2 gap-8 sm:grid-cols-3 lg:col-span-7"
                    >
                        <div>
                            <h2 className="l2-pixel text-l2-turquoise">
                                Navigate
                            </h2>
                            <ul className="mt-4 space-y-2">
                                {nav.map((item) => (
                                    <li key={item.id}>
                                        <NavLink
                                            item={item}
                                            current={current}
                                            className="l2-navlink"
                                        />
                                    </li>
                                ))}
                            </ul>
                        </div>
                        <div>
                            <h2 className="l2-pixel text-l2-turquoise">
                                Programs
                            </h2>
                            <ul className="mt-4 space-y-2">
                                <li>
                                    <a
                                        href={sectionHref("programs", current)}
                                        className="l2-navlink"
                                    >
                                        Language
                                    </a>
                                </li>
                                <li>
                                    <a
                                        href={sectionHref("toefl", current)}
                                        className="l2-navlink"
                                    >
                                        TOEFL ITP preparation
                                    </a>
                                </li>
                                <li>
                                    <a
                                        href={sectionHref("programs", current)}
                                        className="l2-navlink"
                                    >
                                        Logic
                                    </a>
                                </li>
                                <li>
                                    <Link prefetch href={blog()} className="l2-navlink">
                                        Blog
                                    </Link>
                                </li>
                            </ul>
                        </div>
                        <div>
                            <h2 className="l2-pixel text-l2-turquoise">
                                Account
                            </h2>
                            <ul className="mt-4 space-y-2">
                                <li>
                                    <Link prefetch href={login()} className="l2-navlink">
                                        Login
                                    </Link>
                                </li>
                                <li>
                                    <Link prefetch
                                        href={register()}
                                        className="l2-navlink"
                                    >
                                        Register
                                    </Link>
                                </li>
                            </ul>
                        </div>
                    </nav>
                </div>

                <div className="mt-16 flex flex-col gap-4 border-t border-[var(--line)] pt-6 text-sm text-[var(--muted)] lg:flex-row lg:justify-between">
                    <p>
                        © {new Date().getFullYear()} L2 Academy. All rights
                        reserved.
                    </p>
                    <p>Built by Arkakode.</p>
                </div>
            </Container>
        </footer>
    );
}
