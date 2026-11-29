/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Container } from '@/components/atoms/container';
import { Cta } from '@/components/atoms/cta';
import { Pixel } from '@/components/atoms/pixel';
import { check } from '@/components/atoms/pixel-art';
import { PixelTag } from '@/components/atoms/pixel-tag';
import { PatternPuzzle } from '@/components/molecules/pattern-puzzle';
import { SectionHeading } from '@/components/molecules/section-heading';
import { levels, programs } from '@/lib/landing/content';
import { register } from '@/routes';

export function Programs() {
    const { language, logic } = programs;

    return (
        <section id="programs" aria-labelledby="programs-title" className="py-24 lg:py-36">
            <Container>
                <SectionHeading id="programs-title" text={programs.heading} className="max-w-[14ch]" />

                <div className="mt-14 grid gap-[var(--gutter)] lg:mt-20 lg:grid-cols-12">
                    <article data-variant="language" aria-labelledby="language-title" className="notch-2 px-outline bg-white p-6 sm:p-10 lg:col-span-7">
                        <div className="flex flex-wrap items-start justify-between gap-4">
                            <h3 id="language-title" className="l2-display text-[length:var(--t-l)] text-l2-purple">
                                {language.name}
                            </h3>
                            <PixelTag className="bg-l2-purple text-white">English + TOEFL ITP</PixelTag>
                        </div>
                        <p className="mt-4 max-w-[32rem] text-l2-muted">{language.summary}</p>

                        <ul className="mt-8 grid grid-cols-2 gap-3 sm:grid-cols-4">
                            {language.skills.map((skill) => (
                                <li key={skill.name} className="notch flex flex-col items-center gap-3 bg-l2-alice px-3 pt-5 pb-4">
                                    <span className="grid h-[calc(var(--px)*13)] place-items-end">
                                        <Pixel sprite={skill.sprite} />
                                    </span>
                                    <span className="l2-title text-[0.9375rem]">{skill.name}</span>
                                </li>
                            ))}
                        </ul>

                        <div className="mt-10">
                            <p className="l2-pixel text-l2-purple">Proficiency levels</p>
                            <ol className="mt-3 flex items-end gap-1.5" aria-label="Five levels from A1 to C1">
                                {levels.map((level, i) => (
                                    <li
                                        key={level}
                                        className="flex flex-1 items-end justify-center bg-l2-purple pb-2 text-white"
                                        style={{ height: `calc(var(--px) * ${5 + i * 3})` }}
                                    >
                                        <span className="l2-pixel">{level}</span>
                                    </li>
                                ))}
                            </ol>
                        </div>

                        <ul className="mt-8 space-y-2">
                            {language.extras.map((extra) => (
                                <li key={extra} className="flex items-center gap-3">
                                    <Pixel sprite={check} style={{ width: 16, height: 12 }} />
                                    {extra}
                                </li>
                            ))}
                        </ul>

                        <div className="mt-9">
                            <Cta href={register()} withArrow>
                                Start with the pre-test
                            </Cta>
                        </div>
                    </article>

                    <article
                        data-variant="logic"
                        aria-labelledby="logic-title"
                        className="ground-dark notch-2 px-shadow relative overflow-hidden bg-l2-indigo p-6 sm:p-10 lg:col-span-5"
                    >
                        <div className="flex flex-wrap items-start justify-between gap-4">
                            <h3 id="logic-title" className="l2-display text-[length:var(--t-l)]">
                                {logic.name}
                            </h3>
                            <PixelTag className="border-2 border-l2-red text-white">In development</PixelTag>
                        </div>
                        <p className="mt-4 text-l2-alice/85">{logic.summary}</p>
                        <PatternPuzzle label={logic.puzzleLabel} />
                    </article>
                </div>
            </Container>
        </section>
    );
}
