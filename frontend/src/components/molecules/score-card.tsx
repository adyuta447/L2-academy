/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
interface ScoreCardProps {
    label: string;
    score: number | string;
    note: string;
}

export function ScoreCard({ label, score, note }: ScoreCardProps) {
    return (
        <div className="notch-2 bg-l2-alice p-4">
            <p className="l2-pixel text-l2-royal">{label}</p>
            <p className="l2-display mt-2 text-[2.5rem] leading-none tabular-nums">{score}</p>
            <p className="mt-2 text-[0.9375rem] text-l2-muted">{note}</p>
        </div>
    );
}
