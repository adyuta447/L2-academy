import { Cta } from '@/components/atoms/cta';
import { medal } from '@/components/atoms/pixel-art';
import { Notice } from '@/components/atoms/notice';
import { ActivityCard } from '@/components/molecules/activity-card';
import { PageIntro } from '@/components/molecules/page-intro';
import { AppPage } from '@/components/templates/app-page';
import { adminMockTestsCreate, adminMockTestsEdit } from '@/routes';
import type { AdminItem } from '@/types/admin';

export default function AdminMockTests({ items }: { items: AdminItem[] }) {
    return (
        <AppPage innerClassName="grid grid-cols-[minmax(0,1fr)] gap-5">
            <PageIntro
                eyebrow="Admin"
                title="Mock tests."
                lead="Full TOEFL ITP mocks with a time limit for every section. Learners take them in the order listed here."
                aside={
                    <Cta href={adminMockTestsCreate()} withArrow className="justify-self-start lg:justify-self-end">
                        Add mock test
                    </Cta>
                }
            />
            {items.length > 0 ? (
                <ol className="grid gap-2">
                    {items.map((item) => (
                        <li key={item.id}>
                            <ActivityCard title={item.title} meta={`3 sections, ${item.detail}`} status={item.published ? 'published' : 'draft'} href={adminMockTestsEdit(item.id)} sprite={medal} />
                        </li>
                    ))}
                </ol>
            ) : (
                <Notice className="text-l2-muted">No mock tests yet.</Notice>
            )}
        </AppPage>
    );
}
