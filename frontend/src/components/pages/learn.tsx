import { Cta } from '@/components/atoms/cta';
import { Notice } from '@/components/atoms/notice';
import { LevelTabs } from '@/components/molecules/level-tabs';
import { NextUpCard } from '@/components/molecules/next-up-card';
import { PageIntro } from '@/components/molecules/page-intro';
import { ActivityList } from '@/components/organisms/activity-list';
import { AppPage } from '@/components/templates/app-page';
import { skills } from '@/lib/learn/skills';
import { learn, learnMaterial, preTest } from '@/routes';
import type { LearnData } from '@/types/learn';

export default function Learn({ placement, level, levels, lessons }: LearnData) {
    const summary = levels.find((item) => item.level === level);
    const next = lessons.find((lesson) => lesson.status === 'current' || lesson.status === 'open');
    const previous = levels[levels.findIndex((item) => item.level === level) - 1];
    const items = lessons.map((lesson, index) => ({
        id: lesson.id,
        title: lesson.title,
        skill: lesson.skill,
        status: lesson.status,
        href: learnMaterial(lesson.id),
        meta: `Lesson ${index + 1}, ${skills[lesson.skill].label}, ${lesson.minutes} min`,
    }));

    return (
        <AppPage innerClassName="grid grid-cols-[minmax(0,1fr)] gap-5">
            <PageIntro
                eyebrow="Learn"
                title={`Your ${level} lessons.`}
                lead={placement ? 'Lessons open one at a time. Finish a lesson and its quiz to unlock the next one.' : 'Take the pre-test first so we can place you at the right level.'}
                aside={
                    !placement && (
                        <Cta href={preTest()} withArrow className="justify-self-start lg:justify-self-end">
                            Take the pre-test
                        </Cta>
                    )
                }
            />

            <LevelTabs levels={levels} current={level} href={learn} />

            {placement && summary && !summary.locked && (
                <NextUpCard done={summary.done} total={summary.total} next={next && { title: next.title, href: learnMaterial(next.id), label: next.status === 'current' ? 'Continue' : 'Start' }} />
            )}

            {summary?.locked && previous && (
                <Notice>
                    {level} opens once you finish every {previous.level} lesson. Here is what is waiting for you.
                </Notice>
            )}

            <ActivityList key={level} title="Lessons" noun="lessons" items={items} />
        </AppPage>
    );
}
