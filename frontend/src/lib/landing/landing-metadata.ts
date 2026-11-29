/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { Metadata } from 'next';
import { meta, site } from '@/lib/landing/content';
import type { LandingPage } from '@/types/landing';

const paths: Record<LandingPage, string> = { home: '/', about: '/about', blog: '/blog' };

export function landingMetadata(page: LandingPage): Metadata {
    const { title, description } = meta[page];
    const fullTitle = `${title} | ${site.name}`;

    return {
        title: { absolute: fullTitle },
        description,
        alternates: { canonical: paths[page] },
        openGraph: {
            type: 'website',
            siteName: site.name,
            url: paths[page],
            title: fullTitle,
            description,
            images: ['/images/landing/og.png'],
        },
        twitter: { card: 'summary_large_image' },
    };
}
