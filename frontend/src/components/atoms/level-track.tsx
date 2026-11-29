/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { levels } from "@/lib/landing/content";
import { cn } from "@/lib/utils";
import type { CefrLevel } from "@/types/dashboard";

interface LevelTrackProps {
    current: CefrLevel | null;
    className?: string;
}

export function LevelTrack({ current, className }: LevelTrackProps) {
    const currentIndex = current ? levels.indexOf(current) : -1;

    return (
        <ol
            aria-label="English levels"
            className={cn("grid grid-cols-5 gap-1", className)}
        >
            {levels.map((level, index) => (
                <li
                    key={level}
                    aria-current={index === currentIndex ? "step" : undefined}
                    className={cn(
                        "l2-pixel py-1.5 text-center",
                        index === currentIndex && "bg-l2-royal text-white",
                        index < currentIndex && "bg-l2-royal/30 text-l2-indigo",
                        index > currentIndex && "bg-l2-alice text-l2-muted",
                    )}
                >
                    {level}
                </li>
            ))}
        </ol>
    );
}
