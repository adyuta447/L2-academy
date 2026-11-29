/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Pixel } from "@/components/atoms/pixel";
import { cloud } from "@/components/atoms/pixel-art";
import { Traveller } from "@/components/atoms/traveller";

const clouds = [
    {
        top: "9%",
        scale: 1.6,
        motion: { at: "6vw 0", duration: 95, start: 0.08 },
    },
    {
        top: "34%",
        scale: 1,
        motion: { at: "52vw 0", duration: 130, start: 0.5 },
    },
    {
        top: "62%",
        scale: 1.2,
        motion: { at: "30vw 0", duration: 110, start: 0.32 },
    },
    {
        top: "16%",
        scale: 1.3,
        motion: { at: "78vw 0", duration: 120, start: 0.8 },
    },
];

interface CloudsProps {
    count?: number;
}

export function Clouds({ count = clouds.length }: CloudsProps) {
    return clouds.slice(0, count).map((item) => (
        <Traveller
            key={item.top}
            kind="drift"
            motion={item.motion}
            className="left-0 opacity-90"
            style={{ top: item.top, ["--ps" as string]: item.scale }}
        >
            <Pixel sprite={cloud} />
        </Traveller>
    ));
}
