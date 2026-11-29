/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Pixel } from '@/components/atoms/pixel';
import { bubble, learner, learnerBlink, sparkle } from '@/components/atoms/pixel-art';
import { PixelTag } from '@/components/atoms/pixel-tag';
import { delayStyle } from '@/lib/landing/delay-style';

const stack = ['var(--royal)', 'var(--turquoise)', 'var(--purple)'];

interface ReadingSceneProps {
    words: readonly string[];
}

export function ReadingScene({ words }: ReadingSceneProps) {
    return (
        <>
            {words.map((word, i) => (
                <div key={word} data-bob={1 + i * 1.3} className="absolute" style={{ top: `${8 + i * 11}%`, right: `${8 + (i % 2) * 18}%` }}>
                    <div className="l2-in-pop" style={delayStyle(0.8 + i * 0.1)}>
                        <PixelTag className="border-2 border-l2-indigo bg-white text-l2-indigo">{word}</PixelTag>
                    </div>
                </div>
            ))}
            <div data-bob="4.4" className="absolute top-[12%] left-[10%]">
                <div className="l2-in-pop" style={delayStyle(1.2)}>
                    <Pixel sprite={sparkle} />
                </div>
            </div>

            <div className="absolute right-[10%] bottom-0 flex flex-col items-end">
                {stack.map((color, i) => (
                    <div
                        key={color}
                        className="l2-in-pop flex h-[calc(var(--px)*6*var(--ps))] items-center border-[length:var(--px)] border-l2-indigo"
                        style={{ ...delayStyle(0.55 + (stack.length - i) * 0.08), background: color, width: `calc(var(--px) * ${24 - i * 3} * var(--ps))`, marginRight: `calc(var(--px) * ${i * 2} * var(--ps))` }}
                    >
                        <span className="ml-[18%] h-[calc(var(--px)*1*var(--ps))] w-[40%] bg-white" />
                    </div>
                ))}
            </div>
            <div className="absolute bottom-0 left-[12%]">
                <div data-bob="5.1" className="absolute -top-[40%] left-[70%]">
                    <div className="l2-in-pop relative" style={delayStyle(0.7)}>
                        <Pixel sprite={bubble} />
                        <span className="l2-pixel absolute inset-x-0 top-[18%] text-center text-[clamp(0.6rem,0.45rem+0.5vw,0.8rem)] text-l2-indigo">Aha!</span>
                    </div>
                </div>
                <div className="l2-in-pop" style={delayStyle(0.95)} data-blink>
                    <Pixel sprite={learner} className="eyes-open" />
                    <Pixel sprite={learnerBlink} className="eyes-closed" />
                </div>
            </div>
        </>
    );
}
