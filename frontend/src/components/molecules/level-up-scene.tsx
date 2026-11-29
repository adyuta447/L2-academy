/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Pixel } from "@/components/atoms/pixel";
import {
    arrow,
    book,
    flag,
    learnerCheer,
    shapeTriangle,
    sparkle,
} from "@/components/atoms/pixel-art";
import { accentStyle } from "@/lib/landing/accent-style";
import { delayStyle } from "@/lib/landing/delay-style";

export function LevelUpScene() {
    return (
        <>
            <div
                data-bob="2.6"
                className="absolute top-[10%] left-[46%]"
                style={accentStyle("var(--red)")}
            >
                <div className="l2-in-pop" style={delayStyle(1)}>
                    <Pixel sprite={shapeTriangle} />
                </div>
            </div>
            <div data-bob="3.8" className="absolute top-[8%] right-[9%]">
                <div className="l2-in-pop" style={delayStyle(1.1)}>
                    <Pixel sprite={sparkle} />
                </div>
            </div>

            <div className="absolute bottom-0 left-[6%] flex h-[16%] w-[34%] items-center justify-center border-t-[length:var(--px)] border-l2-turquoise bg-l2-indigo/60">
                <span className="l2-pixel text-white">L1</span>
            </div>
            <div className="absolute right-[6%] bottom-0 flex h-[32%] w-[44%] items-center justify-center border-t-[length:var(--px)] border-l2-turquoise bg-l2-indigo">
                <span className="l2-pixel text-white">L2</span>
            </div>
            <div className="absolute bottom-[21%] left-[41%] -translate-x-1/2 [--ps:1]">
                <div className="l2-in-pop" style={delayStyle(0.7)}>
                    <Pixel sprite={arrow} />
                </div>
            </div>

            <div
                className="absolute bottom-[16%] left-[20%] -translate-x-1/2"
                style={accentStyle("var(--purple)")}
            >
                <div className="l2-in-pop" style={delayStyle(0.9)}>
                    <Pixel sprite={book} />
                </div>
            </div>

            <div className="absolute right-[9%] bottom-[32%] [--ps:1.2]">
                <Pixel sprite={flag} />
            </div>
            <div className="absolute right-[25%] bottom-[32%] [--ps:1.2]">
                <div data-bob="5.1">
                    <div className="l2-in-pop" style={delayStyle(1.2)}>
                        <Pixel sprite={learnerCheer} />
                    </div>
                </div>
            </div>
        </>
    );
}
