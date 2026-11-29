/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Pixel } from '@/components/atoms/pixel';
import { book, bubble, headphones, learner, learnerBlink, monitor26x19, shapeTriangle, sparkle } from '@/components/atoms/pixel-art';
import { accentStyle } from '@/lib/landing/accent-style';
import { delayStyle } from '@/lib/landing/delay-style';

export function StudyScene() {
    return (
        <>
            <div data-depth="0.7" className="absolute inset-0">
                <div data-bob="2.1" className="absolute top-[0%] right-[6%]">
                    <div className="l2-in-pop" style={delayStyle(0.9)}>
                        <Pixel sprite={sparkle} />
                    </div>
                </div>
                <div data-bob="1.2" className="absolute top-[8%] left-[2%]">
                    <div className="l2-in-pop" style={delayStyle(0.97)}>
                        <Pixel sprite={book} />
                    </div>
                </div>
                <div data-bob="3.4" className="absolute top-[14%] right-[14%]">
                    <div className="l2-in-pop" style={delayStyle(1.04)}>
                        <Pixel sprite={headphones} />
                    </div>
                </div>
                <div data-bob="2.8" className="absolute top-[2%] left-[42%] [--ps:1.2] sm:[--ps:1.4]">
                    <div className="l2-in-pop" style={{ ...delayStyle(1.1), ...accentStyle('var(--red)') }}>
                        <Pixel sprite={shapeTriangle} />
                    </div>
                </div>
                <div data-bob="4.2" className="absolute top-[40%] left-[2%]">
                    <div className="l2-in-pop" style={{ ...delayStyle(0.76), ...accentStyle('var(--purple)') }}>
                        <Pixel sprite={sparkle} />
                    </div>
                </div>
            </div>

            <div className="absolute right-[4%] bottom-0 flex flex-col items-center">
                <div className="l2-in-pop relative" style={delayStyle(0.62)}>
                    <Pixel sprite={monitor26x19} />
                    <div className="absolute inset-x-[13%] top-[12%] bottom-[30%] flex flex-col justify-between text-l2-indigo">
                        <span className="l2-pixel text-[clamp(0.5rem,0.35rem+0.5vw,0.7rem)]">Reading · Lesson 3</span>
                        <span className="flex items-center gap-[calc(var(--px)*0.8)]" aria-hidden="true">
                            {[0, 1, 2].map((i) => (
                                <span
                                    key={i}
                                    className={i === 2 ? 'l2-quiz size-[calc(var(--px)*2.4)] border-2 border-l2-indigo' : 'size-[calc(var(--px)*2.4)] border-2 border-l2-indigo'}
                                    style={{ background: i < 2 ? 'var(--royal)' : '#fff' }}
                                />
                            ))}
                            <span className="l2-pixel ml-1 text-[clamp(0.5rem,0.35rem+0.5vw,0.7rem)]">Quiz</span>
                        </span>
                        <span className="h-[calc(var(--px)*1.6)] w-full bg-white" aria-hidden="true">
                            <span className="l2-lesson block h-full w-full origin-left scale-x-[0.64] bg-l2-turquoise" />
                        </span>
                    </div>
                </div>
                <div className="h-[calc(var(--px)*3)] w-[calc(100%+var(--px)*6)] bg-l2-indigo" />
            </div>

            <div className="absolute bottom-0 left-[7%]">
                <div data-bob="5.1" className="absolute -top-[40%] left-[70%]">
                    <div className="l2-in-pop relative" style={delayStyle(0.69)}>
                        <Pixel sprite={bubble} />
                        <span className="l2-pixel absolute inset-x-0 top-[18%] text-center text-[clamp(0.6rem,0.45rem+0.5vw,0.8rem)] text-l2-indigo">Hello!</span>
                    </div>
                </div>
                <div className="l2-in-pop" style={delayStyle(1.11)} data-blink>
                    <Pixel sprite={learner} className="eyes-open" />
                    <Pixel sprite={learnerBlink} className="eyes-closed" />
                </div>
            </div>
        </>
    );
}
