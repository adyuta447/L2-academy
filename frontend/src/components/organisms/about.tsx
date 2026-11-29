/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Container } from "@/components/atoms/container";
import { Pixel } from "@/components/atoms/pixel";
import { check, flag } from "@/components/atoms/pixel-art";
import { ExamScene } from "@/components/molecules/exam-scene";
import { ExerciseScene } from "@/components/molecules/exercise-scene";
import { GuidedScene } from "@/components/molecules/guided-scene";
import { MaterialsScene } from "@/components/molecules/materials-scene";
import { ProgressScene } from "@/components/molecules/progress-scene";
import { SectionHeading } from "@/components/molecules/section-heading";
import { about } from "@/lib/landing/content";

const scenes = [
    GuidedScene,
    MaterialsScene,
    ExerciseScene,
    ProgressScene,
    ExamScene,
];

interface AboutProps {
    headingAs?: "h1" | "h2";
}

export function About({ headingAs = "h2" }: AboutProps) {
    const total = about.points.length;

    return (
        <section
            id="about"
            aria-labelledby="about-title"
            className="bg-l2-alice py-24 lg:py-32"
        >
            <Container>
                <div className="grid gap-x-[var(--gutter)] gap-y-8 lg:grid-cols-12 lg:items-end">
                    <SectionHeading
                        id="about-title"
                        as={headingAs}
                        text={about.heading}
                        className="lg:col-span-7"
                    />
                    <div className="lg:col-span-5">
                        <p
                            data-reveal="up"
                            className="l2-title text-[length:var(--t-m)] text-l2-indigo"
                        >
                            {about.lead}
                        </p>
                        <p data-reveal="up" className="mt-4 text-l2-muted">
                            {about.body}
                        </p>
                    </div>
                </div>

                <div data-about-board className="mt-14 lg:mt-20">
                    <div className="notch-2 px-outline grid overflow-clip bg-white lg:grid-cols-12">
                        <figure className="sticky top-[72px] z-10 lg:relative lg:top-auto lg:col-span-5">
                            <div
                                data-about-stage
                                className="px-grid relative aspect-[4/3] overflow-hidden bg-l2-alice [--ps:1.2] sm:[--ps:1.6] lg:aspect-auto lg:h-full lg:min-h-[34rem] lg:[--ps:1.8]"
                                role="img"
                                aria-label="Pixel illustrations of the five points: a learner walking a marked path, video lessons and books sorted by skill, an exercise being answered and explained, progress bars rising, and a timed mock test ending in a medal."
                            >
                                {scenes.map((Scene, i) => (
                                    <div
                                        key={i}
                                        data-about-scene={i}
                                        data-active={i === 0}
                                        className="l2-scene"
                                    >
                                        <Scene />
                                    </div>
                                ))}
                            </div>
                            <figcaption className="l2-pixel flex items-center justify-between gap-3 bg-l2-indigo px-5 py-3 text-white lg:absolute lg:inset-x-0 lg:bottom-0">
                                <span data-about-caption>
                                    1/{total} · {about.points[0].title}
                                </span>
                                <span className="hidden text-l2-turquoise sm:inline">
                                    L2 · how it works
                                </span>
                            </figcaption>
                        </figure>

                        <div className="border-t-2 border-l2-indigo p-6 sm:p-10 lg:col-span-7 lg:border-t-0 lg:border-l-2">
                            <div
                                className="flex items-center gap-4"
                                aria-hidden="true"
                            >
                                <span className="l2-pixel w-[5.5rem] shrink-0 text-l2-royal">
                                    <span data-about-count>{total}</span>/
                                    {total} done
                                </span>
                                <span
                                    className="grid flex-1 gap-1"
                                    style={{
                                        gridTemplateColumns: `repeat(${total}, minmax(0, 1fr))`,
                                    }}
                                >
                                    {about.points.map((point) => (
                                        <span
                                            key={point.title}
                                            data-about-seg
                                            data-done="true"
                                            className="l2-about-seg h-[calc(var(--px)*2)]"
                                        />
                                    ))}
                                </span>
                            </div>

                            <ul className="mt-6">
                                {about.points.map((point) => (
                                    <li
                                        key={point.title}
                                        data-about-point
                                        data-done="true"
                                        data-current={false}
                                        className="l2-about-point flex gap-5 border-b border-[var(--line)] py-5 last:border-b-0 last:pb-0"
                                    >
                                        <span className="relative mt-0.5 grid size-10 shrink-0 place-items-center">
                                            <span
                                                data-about-flag
                                                className="l2-about-point__flag notch grid size-10 place-items-center bg-l2-alice"
                                            >
                                                <Pixel
                                                    sprite={flag}
                                                    style={{
                                                        width: 18,
                                                        height: 24,
                                                    }}
                                                />
                                            </span>
                                            <span className="l2-about-point__check notch absolute inset-0 grid place-items-center bg-l2-royal text-white">
                                                <Pixel
                                                    sprite={check}
                                                    style={{
                                                        width: 16,
                                                        height: 12,
                                                    }}
                                                />
                                            </span>
                                        </span>
                                        <span>
                                            <span className="l2-title block text-[1.25rem] font-extrabold">
                                                {point.title}
                                            </span>
                                            <span className="mt-1 block text-l2-muted">
                                                {point.text}
                                            </span>
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        </div>
                    </div>
                </div>
            </Container>
        </section>
    );
}
