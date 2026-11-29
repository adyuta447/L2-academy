/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { ComponentProps } from "react";
import { cn } from "@/lib/utils";

interface PixelButtonProps extends ComponentProps<"button"> {
    variant?: "primary" | "ghost" | "danger";
    size?: "md" | "sm";
}

export function PixelButton({
    variant = "primary",
    size = "md",
    type = "button",
    className,
    ...props
}: PixelButtonProps) {
    return (
        <button
            type={type}
            className={cn(
                "l2-btn notch",
                variant !== "primary" && `l2-btn--${variant}`,
                size === "sm" && "l2-btn--sm",
                className,
            )}
            {...props}
        />
    );
}
