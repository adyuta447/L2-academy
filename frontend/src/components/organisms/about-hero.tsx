/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Cta } from "@/components/atoms/cta";
import { GreetingRise } from "@/components/molecules/greeting-rise";
import { LevelUpScene } from "@/components/molecules/level-up-scene";
import { PageHero } from "@/components/organisms/page-hero";
import { aboutHero } from "@/lib/landing/content";
import { delayStyle } from "@/lib/landing/delay-style";
import { dashboard, register } from "@/routes";

interface AboutHeroProps {
    signedIn: boolean;
}

export function AboutHero({ signedIn }: AboutHeroProps) {
    return (
        <PageHero
            titleId="about-hero-title"
            tag={aboutHero.tag}
            lines={aboutHero.lines}
            stopColors={["var(--purple)", "var(--turquoise)"]}
            fit={9.6}
            body={aboutHero.body}
            sky="bg-[color-mix(in_srgb,var(--purple)_9%,white)]"
            backdrop={<GreetingRise greetings={aboutHero.greetings} />}
            figureLabel="Pixel illustration: a learner cheers on a higher block marked L2 with a flag, next to a lower block marked L1. A book rests on L1 for language, and a triangle floats above for logic."
            figure={<LevelUpScene />}
        >
            <dl
                style={delayStyle(0.45)}
                className="l2-in-up mt-9 grid max-w-[40rem] sm:grid-cols-2"
            >
                {aboutHero.meanings.map((meaning) => (
                    <div
                        key={meaning.term}
                        className="border-[var(--line)] py-4 pr-5 not-first:border-t sm:first:pr-6 sm:not-first:border-t-0 sm:not-first:border-l sm:last:pl-6"
                    >
                        <dt className="l2-pixel text-l2-royal">
                            {meaning.term}
                        </dt>
                        <dd className="mt-2 text-[0.9375rem] text-l2-indigo">
                            {meaning.text}
                        </dd>
                    </div>
                ))}
            </dl>
            <div
                style={delayStyle(0.55)}
                className="l2-in-up mt-9 flex flex-wrap gap-4"
            >
                <Cta href={signedIn ? dashboard() : register()} withArrow>
                    Start learning
                </Cta>
                <Cta href="#about" variant="ghost">
                    See how it works
                </Cta>
            </div>
        </PageHero>
    );
}
