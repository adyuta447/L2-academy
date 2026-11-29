/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Pixel } from "@/components/atoms/pixel";
import type { Sprite } from "@/components/atoms/pixel-art";
import { cn } from "@/lib/utils";

const sizes = {
    sm: "size-7 p-1",
    md: "size-9 p-1.5",
} as const;

interface SpriteTileProps {
    sprite: Sprite;
    size?: keyof typeof sizes;
    className?: string;
}

export function SpriteTile({
    sprite,
    size = "md",
    className,
}: SpriteTileProps) {
    return (
        <span
            className={cn("l2-tile notch", sizes[size], className)}
            aria-hidden="true"
        >
            <Pixel sprite={sprite} style={{ width: "100%", height: "100%" }} />
        </span>
    );
}
