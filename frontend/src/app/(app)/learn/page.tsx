import type { Metadata } from 'next';
import AppLayout from '@/layouts/app-layout';
import Learn from '@/components/pages/learn';
import { api } from '@/lib/api/endpoints';
import { apiGet } from '@/lib/api/server';
import { dashboard, learn } from '@/routes';
import type { LearnData } from '@/types/learn';

export const metadata: Metadata = { title: 'Learn' };

export default async function Page({ searchParams }: PageProps<'/learn'>) {
    const { level } = await searchParams;
    const data = await apiGet<LearnData>(api.learn.index(typeof level === 'string' ? level : undefined));

    return (
        <AppLayout breadcrumbs={[{ title: 'Dashboard', href: dashboard() }, { title: 'Learn', href: learn() }]}>
            <Learn {...data} />
        </AppLayout>
    );
}
