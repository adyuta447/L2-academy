import { Cta } from '@/components/atoms/cta';
import { LevelTabs } from '@/components/molecules/level-tabs';
import { PageIntro } from '@/components/molecules/page-intro';
import { ActivityList } from '@/components/organisms/activity-list';
import { AppPage } from '@/components/templates/app-page';
import { skills } from '@/lib/learn/skills';
import { adminMaterials, adminMaterialsCreate, adminMaterialsEdit } from '@/routes';
import type { AdminLevelList } from '@/types/admin';

const kinds = {
    lessons: {
        noun: 'lessons',
        title: 'Lessons',
        unit: 'Lesson',
        lead: 'Learners open lessons in this order, skill by skill. Each lesson ends with a three question quiz. The tabs count published lessons.',
        add: 'Add lesson',
        list: adminMaterials,
        create: adminMaterialsCreate,
        edit: adminMaterialsEdit,
    },
};

export default function AdminContent({ kind, level, levels, items }: AdminLevelList & { kind: keyof typeof kinds }) {
    const config = kinds[kind];
    const list = items.map((item, index) => ({
        id: item.id,
        title: item.title,
        skill: item.skill,
        status: item.published ? ('published' as const) : ('draft' as const),
        href: config.edit(item.id),
        meta: `${config.unit} ${item.position ?? index + 1}, ${skills[item.skill].label}, ${item.detail}`,
    }));

    return (
        <AppPage innerClassName="grid grid-cols-[minmax(0,1fr)] gap-5">
            <PageIntro
                eyebrow="Admin"
                title={`${level} ${config.noun}.`}
                lead={config.lead}
                aside={
                    <Cta href={config.create(level)} withArrow className="justify-self-start lg:justify-self-end">
                        {config.add}
                    </Cta>
                }
            />
            <LevelTabs levels={levels} current={level} href={config.list} />
            <ActivityList key={level} title={config.title} noun={config.noun} items={list} />
        </AppPage>
    );
}
