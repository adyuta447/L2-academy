/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import Link from "next/link";
import type { ComponentProps, ReactNode } from "react";
import { Pixel } from "@/components/atoms/pixel";
import { arrowGlyph } from "@/components/atoms/pixel-art";
import { cn } from "@/lib/utils";

interface CtaProps {
    href: NonNullable<ComponentProps<typeof Link>["href"]>;
    children: ReactNode;
    variant?: "primary" | "ghost" | "light" | "onroyal";
    size?: "md" | "sm";
    withArrow?: boolean;
    prefetch?: boolean;
    className?: string;
}

export function Cta({
    href,
    children,
    variant = "primary",
    size = "md",
    withArrow = false,
    prefetch = true,
    className,
}: CtaProps) {
    const classes = cn(
        "l2-btn notch",
        variant !== "primary" && `l2-btn--${variant}`,
        size === "sm" && "l2-btn--sm",
        className,
    );
    const content = (
        <>
            <span>{children}</span>
            {withArrow && (
                <span className="l2-btn__arrow">
                    <Pixel
                        sprite={arrowGlyph}
                        style={{ width: 14, height: 14 }}
                    />
                </span>
            )}
        </>
    );

    if (typeof href === "string" && href.includes("#")) {
        return (
            <a href={href} className={classes}>
                {content}
            </a>
        );
    }

    return (
        <Link prefetch={prefetch} href={href} className={classes}>
            {content}
        </Link>
    );
}
