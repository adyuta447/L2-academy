import { Cta } from '@/components/atoms/cta';
import { ProgressBar } from '@/components/atoms/progress-bar';
import { LevelTabs } from '@/components/molecules/level-tabs';
import { PageIntro } from '@/components/molecules/page-intro';
import { LessonList } from '@/components/organisms/lesson-list';
import { AppPage } from '@/components/templates/app-page';
import { learnMaterial, preTest } from '@/routes';
import type { LearnData } from '@/types/learn';

export default function Learn({ placement, level, levels, lessons }: LearnData) {
    const summary = levels.find((item) => item.level === level);
    const next = lessons.find((lesson) => lesson.status === 'current' || lesson.status === 'open');
    const previous = levels[levels.findIndex((item) => item.level === level) - 1];

    return (
        <AppPage innerClassName="grid grid-cols-[minmax(0,1fr)] gap-5">
            <div className="grid grid-cols-[minmax(0,1fr)] gap-5 lg:grid-cols-[minmax(0,1fr)_19rem] lg:items-end">
                <PageIntro
                    eyebrow="Learn"
                    title={`Your ${level} lessons.`}
                    lead={placement ? 'Lessons open one at a time. Finish a lesson and its quiz to unlock the next one.' : 'Take the pre-test first so we can place you at the right level.'}
                />
                {!placement ? (
                    <Cta href={preTest()} withArrow className="justify-self-start lg:justify-self-end">
                        Take the pre-test
                    </Cta>
                ) : (
                    summary &&
                    !summary.locked && (
                        <div className="notch-2 grid grid-cols-[minmax(0,1fr)] gap-2 bg-l2-alice p-4">
                            <div className="flex items-baseline justify-between gap-3">
                                <p className="l2-pixel text-l2-royal">{next ? 'Up next' : 'Level complete'}</p>
                                <p className="l2-pixel text-l2-muted">
                                    {summary.done} of {summary.total} done
                                </p>
                            </div>
                            {next && <p className="truncate font-semibold">{next.title}</p>}
                            <div className="flex items-center gap-3">
                                <ProgressBar value={summary.total > 0 ? summary.done / summary.total : 0} className="flex-1 bg-white" />
                                {next && (
                                    <Cta href={learnMaterial(next.id)} size="sm" withArrow className="shrink-0">
                                        {next.status === 'current' ? 'Continue' : 'Start'}
                                    </Cta>
                                )}
                            </div>
                        </div>
                    )
                )}
            </div>

            <LevelTabs levels={levels} current={level} />

            {summary?.locked && previous && (
                <p className="notch-2 bg-l2-alice px-4 py-3 text-[0.9375rem]">
                    {level} opens once you finish every {previous.level} lesson. Here is what is waiting for you.
                </p>
            )}

            <LessonList key={level} lessons={lessons} />
        </AppPage>
    );
}
