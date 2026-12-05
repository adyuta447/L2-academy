/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { ReactNode } from "react";
import { cn } from "@/lib/utils";
import "@/styles/landing.css";

interface AppPageProps {
    children: ReactNode;
    className?: string;
    innerClassName?: string;
}

export function AppPage({ children, className, innerClassName }: AppPageProps) {
    return (
        <div
            className={cn(
                "l2 flex-1 bg-white px-4 py-6 sm:px-6 lg:px-8 lg:py-8",
                className,
            )}
        >
            <div
                className={cn("mx-auto w-full max-w-[1200px]", innerClassName)}
            >
                {children}
            </div>
        </div>
    );
}
