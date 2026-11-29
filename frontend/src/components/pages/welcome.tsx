'use client';

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { FinalCta } from '@/components/organisms/final-cta';
import { Faq } from '@/components/organisms/faq';
import { Features } from '@/components/organisms/features';
import { Hero } from '@/components/organisms/hero';
import { Journey } from '@/components/organisms/journey';
import { useSignedIn } from '@/hooks/use-signed-in';
import { LandingLayout } from '@/layouts/landing-layout';
import { Motivation } from '@/components/organisms/motivation';
import { Programs } from '@/components/organisms/programs';
import { Toefl } from '@/components/organisms/toefl';

export default function Welcome() {
    const signedIn = useSignedIn();

    return (
        <LandingLayout page="home">
            <Hero signedIn={signedIn} />
            <Programs />
            <Journey />
            <Features />
            <Toefl />
            <Motivation />
            <Faq />
            <FinalCta signedIn={signedIn} current="home" />
        </LandingLayout>
    );
}
