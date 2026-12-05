import type { Metadata } from 'next';
import { cache } from 'react';
import AppLayout from '@/layouts/app-layout';
import PracticeSet from '@/components/pages/practice-set';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { dashboard, practice, practiceShow } from '@/routes';
import type { PracticeSet as PracticeSetData } from '@/types/practice';

const getSet = cache(async (id: string) => (await apiGet<{ set: PracticeSetData }>(api.practice.show(id))).set);

export async function generateMetadata({ params }: PageProps<'/practice/[id]'>): Promise<Metadata> {
    const { title } = await getSet((await params).id);

    return { title };
}

export default async function Page({ params }: PageProps<'/practice/[id]'>) {
    const set = await getSet((await params).id);

    return (
        <AppLayout
            breadcrumbs={[
                { title: 'Dashboard', href: dashboard() },
                { title: 'Practice', href: practice() },
                { title: set.title, href: practiceShow(set.id) },
            ]}
        >
            <PracticeSet {...set} />
        </AppLayout>
    );
}
