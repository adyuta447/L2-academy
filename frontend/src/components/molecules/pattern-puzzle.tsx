'use client';

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Pixel } from '@/components/atoms/pixel';
import { shapeCircle, shapeDiamond, shapeSquare, shapeTriangle } from '@/components/atoms/pixel-art';
import type { Sprite } from '@/components/atoms/pixel-art';
import { usePatternPuzzle } from '@/hooks/use-pattern-puzzle';

const shapes: Record<string, Sprite> = { triangle: shapeTriangle, square: shapeSquare, circle: shapeCircle, diamond: shapeDiamond };
const sequence = ['triangle', 'square', 'circle', 'triangle', 'square'];
const choices = ['diamond', 'circle', 'triangle'];

interface PatternPuzzleProps {
    label: string;
}

export function PatternPuzzle({ label }: PatternPuzzleProps) {
    const { picked, solved, pick } = usePatternPuzzle({ answer: 'circle' });

    return (
        <div className="mt-8">
            <p className="l2-pixel text-l2-alice">{label}</p>
            <ol className="mt-4 flex flex-wrap items-center gap-3 [--ps:0.8] sm:[--ps:1]" aria-label="Sequence: triangle, square, circle, triangle, square, then a missing shape">
                {sequence.map((shape, i) => (
                    <li key={i} aria-hidden="true">
                        <Pixel sprite={shapes[shape]} />
                    </li>
                ))}
                <li
                    aria-hidden="true"
                    className="notch grid place-items-center border-2 border-dashed border-l2-alice/60"
                    style={{ width: 'calc(var(--px) * 8 * var(--ps))', height: 'calc(var(--px) * 8 * var(--ps))' }}
                >
                    {picked ? <Pixel sprite={shapes[picked]} /> : <span className="l2-pixel text-l2-alice">?</span>}
                </li>
            </ol>
            <div className="mt-6 flex gap-3" role="group" aria-label="Pick the next shape">
                {choices.map((shape) => (
                    <button
                        key={shape}
                        type="button"
                        aria-pressed={picked === shape}
                        aria-label={shape}
                        onClick={() => pick(shape)}
                        className="l2-btn l2-btn--onroyal l2-btn--sm notch !px-3 [--ps:0.6] aria-pressed:bg-white/10"
                    >
                        <Pixel sprite={shapes[shape]} />
                    </button>
                ))}
            </div>
            <p className="mt-4 min-h-[1.6em] text-[0.9375rem] text-l2-alice" aria-live="polite">
                {picked === null ? '' : solved ? 'Correct. The pattern repeats every three shapes.' : 'Not quite. Look for the part that repeats.'}
            </p>
        </div>
    );
}
