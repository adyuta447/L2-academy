/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { cn } from '@/lib/utils';

interface FilterChipsProps<T extends string> {
    label: string;
    options: { value: T; label: string }[];
    value: T;
    onChange: (value: T) => void;
}

export function FilterChips<T extends string>({ label, options, value, onChange }: FilterChipsProps<T>) {
    return (
        <div role="group" aria-label={label} className="flex flex-wrap gap-2">
            {options.map((option) => (
                <button
                    key={option.value}
                    type="button"
                    aria-pressed={option.value === value}
                    onClick={() => onChange(option.value)}
                    className={cn(
                        'l2-pixel notch px-3 py-2 transition-colors',
                        option.value === value ? 'bg-l2-indigo text-white' : 'bg-l2-alice text-l2-indigo hover:bg-l2-royal hover:text-white',
                    )}
                >
                    {option.label}
                </button>
            ))}
        </div>
    );
}
