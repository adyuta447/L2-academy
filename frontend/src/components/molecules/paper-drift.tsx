/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Traveller } from '@/components/atoms/traveller';

const pages = [
    { top: '8%', lines: [80, 60, 70], motion: { at: '8vw 0', duration: 70, start: 0.1 } },
    { top: '30%', lines: [70, 85, 50], motion: { at: '58vw 0', duration: 90, start: 0.55 } },
    { top: '56%', lines: [60, 75, 65], motion: { at: '46vw 0', duration: 80, start: 0.35 } },
    { top: '18%', lines: [85, 55, 70], motion: { at: '80vw 0', duration: 100, start: 0.8 } },
];

export function PaperDrift() {
    return pages.map((page) => (
        <Traveller key={page.top} kind="drift" motion={page.motion} className="left-0 opacity-90" style={{ top: page.top }}>
            <span className="notch flex h-[calc(var(--px)*16)] w-[calc(var(--px)*12)] flex-col gap-[var(--px)] bg-white p-[calc(var(--px)*2)] px-shadow">
                {page.lines.map((width, i) => (
                    <span key={i} className="h-[var(--px)] bg-l2-indigo/25" style={{ width: `${width}%` }} />
                ))}
            </span>
        </Traveller>
    ));
}
