/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { ComponentProps } from 'react';
import InputError from '@/components/input-error';
import { Label } from '@/components/ui/label';
import { cn } from '@/lib/utils';

interface SelectFieldProps extends ComponentProps<'select'> {
    label: string;
    name: string;
    options: { value: string; label: string }[];
    error?: string;
    hint?: string;
}

export function SelectField({ label, name, options, error, hint, className, ...props }: SelectFieldProps) {
    const id = props.id ?? name;

    return (
        <div className={cn('grid gap-2', className)}>
            <Label htmlFor={id}>{label}</Label>
            <select data-slot="input" id={id} name={name} aria-invalid={error ? true : undefined} aria-describedby={error ? `${id}-error` : hint ? `${id}-hint` : undefined} className="w-full cursor-pointer" {...props}>
                {options.map((option) => (
                    <option key={option.value} value={option.value}>
                        {option.label}
                    </option>
                ))}
            </select>
            {hint && !error && (
                <p id={`${id}-hint`} className="text-[0.875rem] text-l2-muted">
                    {hint}
                </p>
            )}
            <InputError id={`${id}-error`} message={error} />
        </div>
    );
}
