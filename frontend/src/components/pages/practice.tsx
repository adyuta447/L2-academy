import { Cta } from '@/components/atoms/cta';
import { PageIntro } from '@/components/molecules/page-intro';
import { PlanNotice } from '@/components/molecules/plan-notice';
import { ActivityList } from '@/components/organisms/activity-list';
import { AppPage } from '@/components/templates/app-page';
import { plural } from '@/lib/dashboard/format';
import { categories } from '@/lib/practice/categories';
import { practiceShow, preTest } from '@/routes';
import type { CefrLevel } from '@/types/dashboard';
import type { PracticeSetSummary } from '@/types/practice';

interface PracticeProps {
    sets: PracticeSetSummary[];
    access: boolean;
    placement: CefrLevel | null;
}

export default function Practice({ sets, access, placement }: PracticeProps) {
    const items = sets.map((set) => ({
        id: set.id,
        title: set.title,
        skill: set.skill,
        status: !access ? ('locked' as const) : set.attempted ? ('done' as const) : ('open' as const),
        href: practiceShow(set.id),
        meta: `${categories[set.skill].label}, ${set.questions_count > 0 ? plural(set.questions_count, 'question') : 'writing prompt'}`,
    }));

    return (
        <AppPage innerClassName="grid grid-cols-[minmax(0,1fr)] gap-5">
            <PageIntro
                eyebrow="Practice"
                title="TOEFL ITP practice."
                lead="Short sets for each part of the test, with the right answer and an explanation for every question. Redo any set as often as you like."
                aside={
                    !placement && (
                        <Cta href={preTest()} withArrow className="justify-self-start lg:justify-self-end">
                            Take the pre-test
                        </Cta>
                    )
                }
            />

            {!access && <PlanNotice>Practice sets come with a plan. Pick one to start practising.</PlanNotice>}

            <ActivityList title="Practice sets" noun="practice sets" items={items} groups={categories} allLabel="All parts" />
        </AppPage>
    );
}
