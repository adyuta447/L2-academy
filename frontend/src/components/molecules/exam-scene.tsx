/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Pixel } from "@/components/atoms/pixel";
import { medal, sparkle } from "@/components/atoms/pixel-art";
import { accentStyle } from "@/lib/landing/accent-style";

export function ExamScene() {
    return (
        <div
            className="absolute inset-0 flex items-center justify-center gap-[6%] px-[8%]"
            style={accentStyle("var(--purple)")}
        >
            <div className="notch-2 px-outline w-[46%] bg-white p-4">
                <p className="l2-pixel text-l2-purple">Mock test · Reading</p>
                <ul className="mt-3 space-y-2.5">
                    {[90, 70, 84, 60, 76, 52].map((width, i) => (
                        <li key={i} className="flex items-center gap-2">
                            <span
                                data-s4-dot
                                className="l2-dot size-2.5 shrink-0"
                            />
                            <span
                                className="h-2 bg-l2-indigo/15"
                                style={{ width: `${width}%` }}
                            />
                        </li>
                    ))}
                </ul>
            </div>
            <div className="flex flex-col items-center gap-4">
                <span className="notch bg-l2-indigo px-4 py-3 text-white">
                    <span className="l2-pixel block text-[0.7rem] text-l2-turquoise">
                        Time left
                    </span>
                    <span
                        data-s4-timer
                        className="l2-pixel mt-1 block text-[1.6rem] tabular-nums"
                    >
                        25:00
                    </span>
                </span>
                <div data-s4-medal className="relative">
                    <Pixel sprite={medal} />
                    <span className="absolute -top-3 -right-5 [--ps:1]">
                        <Pixel sprite={sparkle} />
                    </span>
                </div>
            </div>
        </div>
    );
}
