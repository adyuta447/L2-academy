/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import Link from "next/link";
import type { ReactNode } from "react";
import { Pixel } from "@/components/atoms/pixel";
import { arrowGlyph } from "@/components/atoms/pixel-art";

export function BackLink({
    href,
    children,
}: {
    href: string;
    children: ReactNode;
}) {
    return (
        <Link
            prefetch
            href={href}
            className="l2-link inline-flex items-center gap-2 justify-self-start text-[0.9375rem] font-semibold"
        >
            <Pixel
                sprite={arrowGlyph}
                style={{ width: 12, height: 12, rotate: "180deg" }}
            />
            {children}
        </Link>
    );
}
