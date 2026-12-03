/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

export function Notice({
    children,
    className,
}: {
    children: ReactNode;
    className?: string;
}) {
    return (
        <p
            className={cn(
                "notch-2 bg-l2-alice px-4 py-3 text-[0.9375rem]",
                className,
            )}
        >
            {children}
        </p>
    );
}
