/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Pixel } from "@/components/atoms/pixel";
import type { Sprite } from "@/components/atoms/pixel-art";
import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

interface StatCardProps {
    label: string;
    value: string | number;
    note?: string;
    sprite?: Sprite;
    className?: string;
    children?: ReactNode;
}

export function StatCard({
    label,
    value,
    note,
    sprite,
    className,
    children,
}: StatCardProps) {
    return (
        <article
            className={cn(
                "notch-2 px-outline relative flex flex-col bg-white p-4 sm:p-6",
                className,
            )}
        >
            <h3 className="l2-pixel min-h-[2.5em] text-l2-muted sm:pr-14">
                {label}
            </h3>
            {sprite && (
                <span
                    className="absolute top-5 right-5 max-sm:hidden"
                    aria-hidden="true"
                >
                    <Pixel sprite={sprite} scale={0.7} />
                </span>
            )}
            <p className="l2-title mt-auto pt-3 text-[length:var(--t-l)] font-extrabold sm:pt-6">
                {value}
            </p>
            {note && (
                <p className="mt-1 text-[0.9375rem] text-l2-muted max-sm:hidden">
                    {note}
                </p>
            )}
            {children && <div className="mt-4">{children}</div>}
        </article>
    );
}
