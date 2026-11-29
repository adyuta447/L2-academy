/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { ReactNode } from "react";
import { PixelTag } from "@/components/atoms/pixel-tag";
import { cn } from "@/lib/utils";

export type StatusTone = "royal" | "turquoise" | "purple" | "ink" | "alice";

const tones: Record<StatusTone, string> = {
    royal: "bg-l2-royal text-white",
    turquoise: "bg-l2-turquoise text-l2-indigo",
    purple: "bg-l2-purple text-white",
    ink: "bg-l2-indigo text-white",
    alice: "bg-l2-alice text-l2-indigo",
};

interface StatusTagProps {
    tone: StatusTone;
    children: ReactNode;
    className?: string;
}

export function StatusTag({ tone, children, className }: StatusTagProps) {
    return (
        <PixelTag className={cn(tones[tone], className)}>{children}</PixelTag>
    );
}
