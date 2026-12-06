'use client';

import { useState } from 'react';
import { Cta } from '@/components/atoms/cta';
import { PageIntro } from '@/components/molecules/page-intro';
import { ScoreCard } from '@/components/molecules/score-card';
import { PreTestSession } from '@/components/organisms/pre-test-session';
import { AppPage } from '@/components/templates/app-page';
import { learn } from '@/routes';
import type { PreTestResult, PreTestState } from '@/types/pre-test';

export default function PreTest({ level: placed, test }: PreTestState) {
    const [result, setResult] = useState<PreTestResult | null>(null);
    const level = result?.level ?? placed;

    return (
        <AppPage innerClassName="grid grid-cols-[minmax(0,1fr)] gap-8">
            {level ? (
                <PageIntro
                    eyebrow="Pre-test result"
                    title={`You start at ${level}.`}
                    lead="Your lessons begin at this level, one skill at a time. The levels below it stay open if you want to review."
                    aside={<ScoreCard label="Your level" score={level} note={result ? `${result.score} of ${result.total} correct.` : 'From your pre-test.'} />}
                >
                    <Cta href={learn(level)} withArrow className="mt-5 justify-self-start">
                        See your {level} lessons
                    </Cta>
                </PageIntro>
            ) : test ? (
                <PreTestSession key={test.id} test={test} onResult={setResult} />
            ) : (
                <PageIntro eyebrow="Pre-test" title="Not open yet." lead="The pre-test is not available right now. You can look at the A1 lessons in the meantime.">
                    <Cta href={learn('A1')} withArrow className="mt-5 justify-self-start">
                        See A1 lessons
                    </Cta>
                </PageIntro>
            )}
        </AppPage>
    );
}
