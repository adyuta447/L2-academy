/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
const waveform = [3, 5, 2, 6, 4, 6, 3, 5, 2, 4, 6, 3, 2, 5, 4, 3, 6, 2, 4, 5];

export function ListeningStimulus() {
    return (
        <span className="mt-2 flex h-6 items-end gap-[3px]" aria-hidden="true">
            {waveform.map((h, i) => (
                <span key={i} className="w-1.5" style={{ height: h * 4, background: i < 9 ? 'var(--purple)' : 'var(--alice)' }} />
            ))}
        </span>
    );
}
