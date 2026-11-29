/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { PixelTag } from "@/components/atoms/pixel-tag";
import { Traveller } from "@/components/atoms/traveller";
import { Clouds } from "@/components/molecules/clouds";

interface GreetingRiseProps {
    greetings: readonly string[];
}

export function GreetingRise({ greetings }: GreetingRiseProps) {
    return (
        <>
            <Clouds count={2} />
            {greetings.map((word, i) => (
                <Traveller
                    key={word}
                    kind="rise"
                    motion={{
                        at: `0 -${18 + ((i * 37) % 60)}svh`,
                        duration: 26 + (i % 3) * 6,
                        start: i / greetings.length,
                    }}
                    className="opacity-60 max-lg:opacity-40"
                    style={{
                        left: `min(${50 + ((i * 41) % 44)}%, 100% - 7rem)`,
                    }}
                >
                    <PixelTag className="border-2 border-l2-indigo bg-white text-l2-indigo">
                        {word}
                    </PixelTag>
                </Traveller>
            ))}
        </>
    );
}
