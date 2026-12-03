/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { cn } from '@/lib/utils';

export function CountdownTag({ seconds }: { seconds: number }) {
    const minutes = Math.floor(seconds / 60);
    const rest = seconds % 60;

    return (
        <span
            role="timer"
            aria-label={`${minutes} min ${rest} s left`}
            className={cn('l2-pixel notch shrink-0 px-2 py-1 text-white tabular-nums', seconds <= 60 ? 'bg-[var(--red)]' : 'bg-l2-purple')}
        >
            {String(minutes).padStart(2, '0')}:{String(rest).padStart(2, '0')}
        </span>
    );
}
