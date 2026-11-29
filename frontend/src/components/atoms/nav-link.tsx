"use client";

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import Link from "next/link";
import type { ReactNode } from "react";
import { sectionHref } from "@/lib/landing/section-href";
import type { LandingPage } from "@/types/landing";
import { about, blog, home } from "@/routes";

const pageRoutes = { home, about, blog };

interface NavLinkProps {
    item: { id: string; label: string; page?: LandingPage };
    current: LandingPage;
    className?: string;
    onClick?: () => void;
    children?: ReactNode;
}

export function NavLink({
    item,
    current,
    className,
    onClick,
    children,
}: NavLinkProps) {
    const label = children ?? item.label;

    if (item.page && !(item.page === "home" && current === "home")) {
        return (
            <Link
                prefetch
                href={pageRoutes[item.page]()}
                className={className}
                aria-current={item.page === current ? "page" : undefined}
                onClick={onClick}
            >
                {label}
            </Link>
        );
    }

    return (
        <a
            href={sectionHref(item.id, current)}
            data-nav={current === "home" ? item.id : undefined}
            className={className}
            onClick={onClick}
        >
            {label}
        </a>
    );
}
