/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

interface PixelTagProps {
    children: ReactNode;
    className?: string;
}

export function PixelTag({ children, className }: PixelTagProps) {
    return (
        <span
            className={cn(
                "l2-pixel notch inline-flex items-center gap-1.5 px-2 py-1",
                className,
            )}
        >
            {children}
        </span>
    );
}
