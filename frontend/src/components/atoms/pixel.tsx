/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { CSSProperties } from "react";
import type { Sprite } from "@/components/atoms/pixel-art";
import { parseSprite } from "@/lib/landing/parse-sprite";
import { cn } from "@/lib/utils";

interface PixelProps {
    sprite: Sprite;
    scale?: number;
    label?: string;
    className?: string;
    style?: CSSProperties;
}

export function Pixel({
    sprite,
    scale = 1,
    label,
    className,
    style,
}: PixelProps) {
    const { width, height, body } = parseSprite(sprite);

    return (
        <svg
            viewBox={`0 0 ${width} ${height}`}
            shapeRendering="crispEdges"
            className={cn("px-sprite", className)}
            style={{
                width: `calc(var(--px) * ${width} * var(--ps, ${scale}))`,
                height: `calc(var(--px) * ${height} * var(--ps, ${scale}))`,
                ...style,
            }}
            role={label ? "img" : undefined}
            aria-label={label}
            aria-hidden={label ? undefined : true}
            dangerouslySetInnerHTML={{ __html: body }}
        />
    );
}
