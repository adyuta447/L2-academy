/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { cn } from '@/lib/utils';

const heights = [3, 5, 2, 6, 4, 6, 3, 5, 2, 4, 6, 3, 2, 5, 4, 3, 6, 2, 4, 5];

interface WaveformProps {
    progress: number;
    bars?: number;
    rest?: string;
    className?: string;
    barClassName?: string;
}

export function Waveform({ progress, bars = heights.length, rest = 'var(--alice)', className, barClassName = 'w-1.5' }: WaveformProps) {
    const played = Math.round(progress * bars);

    return (
        <span className={cn('flex h-6 items-end gap-[3px]', className)} aria-hidden="true">
            {Array.from({ length: bars }, (_, i) => (
                <span key={i} className={barClassName} style={{ height: heights[i % heights.length] * 4, background: i < played ? 'var(--purple)' : rest }} />
            ))}
        </span>
    );
}
