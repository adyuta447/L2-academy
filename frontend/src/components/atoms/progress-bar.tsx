/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { cn } from "@/lib/utils";

interface ProgressBarProps {
    value: number;
    className?: string;
}

export function ProgressBar({ value, className }: ProgressBarProps) {
    return (
        <span
            className={cn(
                "block h-[calc(var(--px)*2)] w-full bg-l2-alice",
                className,
            )}
            aria-hidden="true"
        >
            <span
                data-fill-bar
                className="block h-full bg-l2-royal"
                style={{ width: `${value * 100}%` }}
            />
        </span>
    );
}
