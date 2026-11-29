'use client';

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Blog } from '@/components/organisms/blog';
import { BlogHero } from '@/components/organisms/blog-hero';
import { FinalCta } from '@/components/organisms/final-cta';
import { useSignedIn } from '@/hooks/use-signed-in';
import { LandingLayout } from '@/layouts/landing-layout';

export default function BlogPage() {
    const signedIn = useSignedIn();

    return (
        <LandingLayout page="blog">
            <BlogHero signedIn={signedIn} />
            <Blog />
            <FinalCta signedIn={signedIn} current="blog" />
        </LandingLayout>
    );
}
