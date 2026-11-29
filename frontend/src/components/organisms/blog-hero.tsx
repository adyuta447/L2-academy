/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Cta } from '@/components/atoms/cta';
import { PaperDrift } from '@/components/molecules/paper-drift';
import { ReadingScene } from '@/components/molecules/reading-scene';
import { PageHero } from '@/components/organisms/page-hero';
import { blogHero } from '@/lib/landing/content';
import { delayStyle } from '@/lib/landing/delay-style';
import { dashboard, register } from '@/routes';

interface BlogHeroProps {
    signedIn: boolean;
}

export function BlogHero({ signedIn }: BlogHeroProps) {
    return (
        <PageHero
            titleId="blog-hero-title"
            tag={blogHero.tag}
            lines={blogHero.lines}
            stopColors={['var(--turquoise)', 'var(--purple)']}
            fit={12}
            body={blogHero.body}
            sky="bg-[color-mix(in_srgb,var(--turquoise)_10%,white)]"
            backdrop={<PaperDrift />}
            figureLabel="Pixel illustration: a learner stands beside a stack of three books while words such as main idea and vocabulary float up from the pages."
            figure={<ReadingScene words={blogHero.words} />}
        >
            <div style={delayStyle(0.5)} className="l2-in-up mt-9 flex flex-wrap gap-4">
                <Cta href="#blog" withArrow>
                    Browse sample posts
                </Cta>
                <Cta href={signedIn ? dashboard() : register()} variant="ghost">
                    Start learning
                </Cta>
            </div>
        </PageHero>
    );
}
