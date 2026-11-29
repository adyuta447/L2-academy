/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Pixel } from '@/components/atoms/pixel';
import { book, monitor22x15 } from '@/components/atoms/pixel-art';
import { accentStyle } from '@/lib/landing/accent-style';

export function MaterialsScene() {
    const shelf = [
        { label: 'Listening · A2', color: 'var(--turquoise)' },
        { label: 'Reading · A2', color: 'var(--purple)' },
        { label: 'Writing · B1', color: 'var(--royal)' },
    ];

    return (
        <div className="absolute inset-0 flex items-center justify-center gap-[6%] px-[8%]">
            <div className="flex flex-col items-center gap-3">
                <div className="relative">
                    <Pixel sprite={monitor22x15} />
                    <span
                        data-s1-play
                        className="absolute top-[38%] left-1/2 -translate-x-1/2 -translate-y-1/2 bg-l2-royal"
                        style={{ width: 'calc(var(--px) * 4 * var(--ps))', height: 'calc(var(--px) * 5 * var(--ps))', clipPath: 'polygon(0 0, 100% 50%, 0 100%)' }}
                    />
                </div>
                <span className="l2-pixel text-l2-indigo">Video lesson 4</span>
            </div>
            <ul className="flex flex-col gap-2 [--ps:1]">
                {shelf.map((item) => (
                    <li key={item.label} data-s1-book className="flex items-center gap-3" style={accentStyle(item.color)}>
                        <Pixel sprite={book} />
                        <span className="l2-pixel text-l2-indigo">{item.label}</span>
                    </li>
                ))}
            </ul>
        </div>
    );
}
