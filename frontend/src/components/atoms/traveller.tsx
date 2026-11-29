/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { CSSProperties, ReactNode } from "react";
import { cn } from "@/lib/utils";

interface TravellerProps {
    kind: "drift" | "rise";
    motion: {
        at: string;
        duration: number;
        start: number;
    };
    className?: string;
    style?: CSSProperties;
    children: ReactNode;
}

export function Traveller({
    kind,
    motion,
    className,
    style,
    children,
}: TravellerProps) {
    return (
        <div
            className={cn(
                kind === "drift" ? "l2-drift" : "l2-rise",
                "absolute",
                className,
            )}
            style={{
                ["--at" as string]: motion.at,
                animationDuration: `${motion.duration}s`,
                animationDelay: `-${motion.duration * motion.start}s`,
                ...style,
            }}
        >
            {children}
        </div>
    );
}
