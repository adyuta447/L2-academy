/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
"use client";

import { cn } from "@/lib/utils";

interface QuestionNavigatorProps {
    answered: boolean[];
    current: number;
    onJump: (index: number) => void;
}

export function QuestionNavigator({
    answered,
    current,
    onJump,
}: QuestionNavigatorProps) {
    return (
        <nav aria-label="Questions in this section">
            <ol className="grid grid-cols-5 gap-2">
                {answered.map((done, index) => (
                    <li key={index}>
                        <button
                            type="button"
                            onClick={() => onJump(index)}
                            aria-current={
                                index === current ? "step" : undefined
                            }
                            aria-label={`Question ${index + 1}${done ? ", answered" : ""}`}
                            className={cn(
                                "l2-pixel notch grid h-10 w-full place-items-center transition-colors",
                                index === current
                                    ? "bg-l2-royal text-white shadow-[0_var(--px)_0_0_var(--ink)]"
                                    : cn(
                                          "hover:shadow-[inset_0_0_0_2px_var(--ink)]",
                                          done
                                              ? "bg-l2-alice text-l2-indigo"
                                              : "bg-white text-l2-muted shadow-[inset_0_0_0_2px_var(--line)]",
                                      ),
                            )}
                        >
                            {index + 1}
                        </button>
                    </li>
                ))}
            </ol>
        </nav>
    );
}
