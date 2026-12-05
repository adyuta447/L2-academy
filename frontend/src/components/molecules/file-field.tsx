/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { ComponentProps } from 'react';
import InputError from '@/components/input-error';
import { Label } from '@/components/ui/label';
import { cn } from '@/lib/utils';

interface FileFieldProps extends Omit<ComponentProps<'input'>, 'type'> {
    id: string;
    label: string;
    error?: string;
    hint?: string;
}

export function FileField({ id, label, error, hint, className, ...props }: FileFieldProps) {
    return (
        <div className={cn('grid gap-2', className)}>
            <Label htmlFor={id}>{label}</Label>
            <input
                type="file"
                data-slot="input"
                id={id}
                aria-invalid={error ? true : undefined}
                aria-describedby={error ? `${id}-error` : hint ? `${id}-hint` : undefined}
                className="h-auto! w-full cursor-pointer py-2.5 file:mr-4 file:cursor-pointer file:bg-l2-alice file:px-3 file:py-1 file:font-semibold"
                {...props}
            />
            {hint && !error && (
                <p id={`${id}-hint`} className="text-[0.875rem] text-l2-muted">
                    {hint}
                </p>
            )}
            <InputError id={`${id}-error`} message={error} />
        </div>
    );
}
