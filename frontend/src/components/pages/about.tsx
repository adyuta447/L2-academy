'use client';

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { About } from '@/components/organisms/about';
import { AboutHero } from '@/components/organisms/about-hero';
import { FinalCta } from '@/components/organisms/final-cta';
import { Team } from '@/components/organisms/team';
import { useSignedIn } from '@/hooks/use-signed-in';
import { LandingLayout } from '@/layouts/landing-layout';

export default function AboutPage() {
    const signedIn = useSignedIn();

    return (
        <LandingLayout page="about">
            <AboutHero signedIn={signedIn} />
            <About />
            <Team />
            <FinalCta signedIn={signedIn} current="about" />
        </LandingLayout>
    );
}
