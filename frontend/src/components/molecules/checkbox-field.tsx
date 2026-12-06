/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { ComponentProps } from "react";
import { cn } from "@/lib/utils";

interface CheckboxFieldProps extends ComponentProps<"input"> {
    label: string;
    name: string;
    hint?: string;
}

export function CheckboxField({
    label,
    name,
    hint,
    className,
    ...props
}: CheckboxFieldProps) {
    const id = props.id ?? name;

    return (
        <div className={cn("flex items-start gap-3", className)}>
            <input
                type="checkbox"
                id={id}
                name={name}
                aria-describedby={hint ? `${id}-hint` : undefined}
                className="mt-0.5 size-5 shrink-0 cursor-pointer accent-[var(--royal)]"
                {...props}
            />
            <div>
                <label
                    htmlFor={id}
                    className="cursor-pointer font-[family-name:var(--font-display)] text-[0.9375rem] font-bold"
                >
                    {label}
                </label>
                {hint && (
                    <p
                        id={`${id}-hint`}
                        className="text-[0.875rem] text-l2-muted"
                    >
                        {hint}
                    </p>
                )}
            </div>
        </div>
    );
}
