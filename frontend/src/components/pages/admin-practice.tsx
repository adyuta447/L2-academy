import { Cta } from '@/components/atoms/cta';
import { PageIntro } from '@/components/molecules/page-intro';
import { ActivityList } from '@/components/organisms/activity-list';
import { AppPage } from '@/components/templates/app-page';
import { setStatus } from '@/lib/admin/practice';
import { adminCategories } from '@/lib/practice/categories';
import { adminPracticeCreate, adminPracticeEdit } from '@/routes';
import type { AdminPracticeSetView } from '@/types/admin';

export default function AdminPractice({ sets }: { sets: AdminPracticeSetView[] }) {
    const items = sets.map((set) => ({
        id: set.id,
        title: set.title,
        skill: set.skill,
        status: setStatus(set),
        href: adminPracticeEdit(set.id),
        meta: `${adminCategories[set.skill].label}${set.skill === 'pretest' && set.active ? ', the one learners take now' : ''}`,
    }));

    return (
        <AppPage innerClassName="grid grid-cols-[minmax(0,1fr)] gap-5">
            <PageIntro
                eyebrow="Admin"
                title="Practice sets."
                lead="Practice for each part of the TOEFL ITP, and the placement test new learners take first. A published set is fixed, so duplicate it to make changes."
                aside={
                    <Cta href={adminPracticeCreate()} withArrow className="justify-self-start lg:justify-self-end">
                        Add practice set
                    </Cta>
                }
            />
            <ActivityList title="Sets" noun="sets" items={items} groups={adminCategories} allLabel="All parts" />
        </AppPage>
    );
}
