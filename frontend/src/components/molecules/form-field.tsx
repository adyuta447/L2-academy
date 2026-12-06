/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { ComponentProps } from "react";
import InputError from "@/components/input-error";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { cn } from "@/lib/utils";

type FormFieldProps = {
    label: string;
    name: string;
    error?: string;
    hint?: string;
    className?: string;
} & (
    | ({ multiline?: false } & ComponentProps<"input">)
    | ({ multiline: true } & ComponentProps<"textarea">)
);

export function FormField({
    label,
    name,
    error,
    hint,
    className,
    multiline,
    ...props
}: FormFieldProps) {
    const id = props.id ?? name;
    const describedBy = error ? `${id}-error` : hint ? `${id}-hint` : undefined;

    return (
        <div className={cn("grid gap-2", className)}>
            <Label htmlFor={id}>{label}</Label>
            {multiline ? (
                <textarea
                    data-slot="input"
                    id={id}
                    name={name}
                    aria-invalid={error ? true : undefined}
                    aria-describedby={describedBy}
                    className="min-h-28 w-full px-3 py-2.5 !h-auto"
                    {...(props as ComponentProps<"textarea">)}
                />
            ) : (
                <Input
                    id={id}
                    name={name}
                    aria-invalid={error ? true : undefined}
                    aria-describedby={describedBy}
                    {...(props as ComponentProps<"input">)}
                />
            )}
            {hint && !error && (
                <p id={`${id}-hint`} className="text-[0.875rem] text-l2-muted">
                    {hint}
                </p>
            )}
            <InputError id={`${id}-error`} message={error} />
        </div>
    );
}
