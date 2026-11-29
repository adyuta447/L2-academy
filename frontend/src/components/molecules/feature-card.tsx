/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

interface FeatureCardProps {
    title: string;
    text: string;
    children: ReactNode;
    className?: string;
}

export function FeatureCard({
    title,
    text,
    children,
    className,
}: FeatureCardProps) {
    return (
        <article
            className={cn(
                "notch-2 px-outline flex flex-col bg-white p-6 sm:p-8",
                className,
            )}
        >
            <h3 className="l2-title text-[1.375rem] font-extrabold">{title}</h3>
            <p className="mt-2 max-w-[28rem] text-[0.9375rem] text-l2-muted">
                {text}
            </p>
            <div className="mt-6 flex-1">{children}</div>
        </article>
    );
}
