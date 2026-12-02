import { Cta } from '@/components/atoms/cta';
import { Notice } from '@/components/atoms/notice';
import { LevelTabs } from '@/components/molecules/level-tabs';
import { NextUpCard } from '@/components/molecules/next-up-card';
import { PageIntro } from '@/components/molecules/page-intro';
import { ActivityList } from '@/components/organisms/activity-list';
import { AppPage } from '@/components/templates/app-page';
import { skills } from '@/lib/learn/skills';
import { practice, practiceShow, preTest } from '@/routes';
import type { PracticeData } from '@/types/practice';

export default function Practice({ placement, level, levels, sets }: PracticeData) {
    const summary = levels.find((item) => item.level === level);
    const next = sets.find((set) => set.status === 'current' || set.status === 'open');
    const previous = levels[levels.findIndex((item) => item.level === level) - 1];
    const items = sets.map((set, index) => ({
        id: set.id,
        title: set.title,
        skill: set.skill,
        status: set.status,
        href: practiceShow(set.id),
        meta: `Set ${index + 1}, ${skills[set.skill].label}, ${set.questions} questions${set.best === null ? '' : `, best ${set.best} of ${set.questions}`}`,
    }));

    return (
        <AppPage innerClassName="grid grid-cols-[minmax(0,1fr)] gap-5">
            <PageIntro
                eyebrow="Practice"
                title={`Your ${level} practice sets.`}
                lead={placement ? 'Short question sets with answer checking and an explanation for every answer. Redo any set as often as you like.' : 'Take the pre-test first so we can place you at the right level.'}
                aside={
                    !placement && (
                        <Cta href={preTest()} withArrow className="justify-self-start lg:justify-self-end">
                            Take the pre-test
                        </Cta>
                    )
                }
            />

            <LevelTabs levels={levels} current={level} href={practice} />

            {placement && summary && !summary.locked && (
                <NextUpCard done={summary.done} total={summary.total} next={next && { title: next.title, href: practiceShow(next.id), label: 'Start' }} />
            )}

            {summary?.locked && previous && (
                <Notice>
                    {level} practice opens together with the {level} lessons, once you finish every {previous.level} lesson.
                </Notice>
            )}

            <ActivityList key={level} title="Practice sets" noun="practice sets" items={items} />
        </AppPage>
    );
}
