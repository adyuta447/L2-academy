/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Pixel } from "@/components/atoms/pixel";
import { pointer } from "@/components/atoms/pixel-art";

export function ExerciseScene() {
    const options = ["goes", "going", "gone", "go"];

    return (
        <div className="absolute inset-0 grid place-items-center px-[8%]">
            <div
                data-s2-card
                className="notch-2 px-outline relative w-full max-w-[24rem] bg-white p-4 sm:p-5"
            >
                <p className="l2-pixel text-l2-muted">Exercise 3 · Grammar</p>
                <p className="l2-title mt-2 text-base sm:text-lg">
                    She ___ to class every morning.
                </p>
                <ul className="mt-3 grid grid-cols-2 gap-2 sm:mt-4 lg:grid-cols-1">
                    {options.map((option, i) => (
                        <li
                            key={option}
                            data-s2-option={i}
                            data-picked={i === 0}
                            className="l2-option notch flex items-center gap-3 px-3 py-1.5 text-[0.9375rem] sm:py-2"
                        >
                            <span className="l2-pixel w-4">
                                {String.fromCharCode(65 + i)}
                            </span>
                            {option}
                        </li>
                    ))}
                </ul>
                <p
                    data-s2-explain
                    className="notch mt-3 bg-l2-alice px-3 py-2 text-xs text-l2-indigo sm:text-sm"
                >
                    Correct. With he, she or it, the present simple verb takes
                    -s.
                </p>
                <div data-s2-pointer className="absolute top-0 left-0 [--ps:1]">
                    <Pixel sprite={pointer} style={{ width: 18, height: 27 }} />
                </div>
            </div>
        </div>
    );
}
