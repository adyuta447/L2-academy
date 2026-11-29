/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { ReactNode } from "react";
import { Container } from "@/components/atoms/container";
import { cn } from "@/lib/utils";

interface HeroWorldProps {
    labelledBy: string;
    sky: string;
    backdrop: ReactNode;
    children: ReactNode;
}

export function HeroWorld({
    labelledBy,
    sky,
    backdrop,
    children,
}: HeroWorldProps) {
    return (
        <section
            id="top"
            aria-labelledby={labelledBy}
            className={cn(
                "relative overflow-clip [--ground:calc(var(--px)*12)] sm:[--ground:calc(var(--px)*14)]",
                sky,
            )}
        >
            <div className="px-grid absolute inset-0" aria-hidden="true" />
            <div
                data-depth="0.25"
                className="pointer-events-none absolute inset-0"
                aria-hidden="true"
            >
                {backdrop}
            </div>
            <div
                className="l2-ground absolute inset-x-0 bottom-0 h-[var(--ground)]"
                aria-hidden="true"
            />

            <Container className="relative grid gap-x-[var(--gutter)] gap-y-6 lg:min-h-[calc(100svh-76px)] lg:grid-cols-12">
                {children}
            </Container>
        </section>
    );
}
