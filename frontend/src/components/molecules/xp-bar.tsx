/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
interface XpBarProps {
    levels: readonly string[];
}

export function XpBar({ levels }: XpBarProps) {
    return (
        <div className="relative h-[var(--px)] bg-l2-alice" aria-hidden="true">
            <div data-xp-fill className="absolute inset-0 bg-l2-royal" style={{ clipPath: 'inset(0 100% 0 0)' }} />
            <div className="absolute inset-0 grid grid-cols-5">
                {levels.map((level) => (
                    <span key={level} className="border-r-2 border-white last:border-r-0" />
                ))}
            </div>
        </div>
    );
}
