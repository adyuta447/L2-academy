import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import Practice from '@/components/pages/practice';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { dashboard, practice } from '@/routes';
import type { PracticeData } from '@/types/practice';

export const metadata: Metadata = { title: 'Practice' };

export default async function Page({ searchParams }: PageProps<'/practice'>) {
    const { level } = await searchParams;
    const data = await apiGet<PracticeData>(api.practice.index(typeof level === 'string' ? level : undefined));

    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }, { title: 'Practice', href: practice() }]}>
            <Practice {...data} />
        </AppLayout>
    );
}
