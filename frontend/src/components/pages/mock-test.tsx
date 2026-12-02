import { Cta } from "@/components/atoms/cta";
import { monitor22x15 } from "@/components/atoms/pixel-art";
import { ActivityCard } from "@/components/molecules/activity-card";
import { PageIntro } from "@/components/molecules/page-intro";
import { ScoreCard } from "@/components/molecules/score-card";
import { AppPage } from "@/components/templates/app-page";
import { mockTestShow, programs } from "@/routes";
import type { MockTestData } from "@/types/mock-test";

export default function MockTests({ access, latest, tests }: MockTestData) {
    return (
        <AppPage innerClassName="grid grid-cols-[minmax(0,1fr)] gap-5">
            <PageIntro
                eyebrow="Mock test"
                title="TOEFL ITP mock tests."
                lead="Full tests with listening, structure and reading sections, each on its own timer. Scores are practice estimates, not official ETS scores."
                aside={
                    latest && (
                        <ScoreCard
                            label="Latest estimate"
                            score={latest.score}
                            note={`Around ${latest.level} level. Best so far ${latest.best}.`}
                        />
                    )
                }
            />

            {!access && (
                <div className="notch-2 flex flex-wrap items-center justify-between gap-3 bg-l2-alice px-4 py-3">
                    <p className="text-[0.9375rem]">
                        Mock tests come with a plan. Pick one to open every
                        test.
                    </p>
                    <Cta href={programs()} size="sm" withArrow>
                        See programs
                    </Cta>
                </div>
            )}

            <section aria-labelledby="tests-title">
                <h2
                    id="tests-title"
                    className="l2-title text-[1.25rem] font-extrabold"
                >
                    Mock tests
                </h2>
                <ol className="mt-3 grid gap-2">
                    {tests.map((test) => (
                        <li key={test.id}>
                            <ActivityCard
                                title={test.title}
                                meta={`${test.sections} sections, ${test.questions} questions, ${test.minutes} min${test.last_score === null ? "" : `, last score ${test.last_score}`}`}
                                status={access ? test.status : "locked"}
                                href={mockTestShow(test.id)}
                                sprite={monitor22x15}
                            />
                        </li>
                    ))}
                </ol>
            </section>
        </AppPage>
    );
}
