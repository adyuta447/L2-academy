/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Pixel } from "@/components/atoms/pixel";
import { PixelTag } from "@/components/atoms/pixel-tag";
import { flag, learner } from "@/components/atoms/pixel-art";

const tile = "calc(var(--px) * 8 * var(--ps))";

export function GuidedScene() {
    return (
        <>
            <PixelTag className="absolute top-[9%] left-[8%] bg-white text-l2-indigo">
                Pre-test result: A2
            </PixelTag>
            <div className="absolute right-[calc(8%+var(--px)*2*var(--ps))] bottom-[calc(20%+var(--px)*7*var(--ps))]">
                <Pixel sprite={flag} />
            </div>
            <div
                data-s0-track
                className="absolute inset-x-[8%] bottom-[20%] flex items-end justify-between"
            >
                {[0, 1, 2, 3, 4].map((i) => (
                    <span
                        key={i}
                        data-s0-tile
                        data-on={i === 0}
                        className="l2-tile notch"
                        style={{
                            width: tile,
                            height: `calc(var(--px) * ${3 + i} * var(--ps))`,
                        }}
                    />
                ))}
            </div>
            <div
                data-s0-walker
                className="absolute bottom-[calc(20%+var(--px)*3*var(--ps))] left-[8%]"
            >
                <Pixel sprite={learner} />
            </div>
            <span className="l2-pixel absolute bottom-[8%] left-[8%] text-l2-indigo">
                Next lesson is always marked
            </span>
        </>
    );
}
