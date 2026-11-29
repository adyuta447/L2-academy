/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { Container } from '@/components/atoms/container';
import { Pixel } from '@/components/atoms/pixel';
import { bell, book, check, flame, lock } from '@/components/atoms/pixel-art';
import { PixelTag } from '@/components/atoms/pixel-tag';
import { ProgressBar } from '@/components/atoms/progress-bar';
import { ActivityCalendar } from '@/components/molecules/activity-calendar';
import { FeatureCard } from '@/components/molecules/feature-card';
import { SectionHeading } from '@/components/molecules/section-heading';
import { features } from '@/lib/landing/content';
import { cn } from '@/lib/utils';

const stats = [
    ['Materials done', '24'],
    ['Practice questions', '186'],
    ['Mock tests', '3'],
    ['Daily streak', '12 days'],
];

export function Features() {
    return (
        <section id="features" aria-labelledby="features-title" className="bg-l2-alice py-24 lg:py-36">
            <Container>
                <div className="flex flex-wrap items-end justify-between gap-6">
                    <SectionHeading id="features-title" text={features.heading} className="max-w-[16ch]" />
                    <PixelTag className="bg-white text-l2-indigo">Illustrations use sample data</PixelTag>
                </div>

                <div className="mt-14 grid grid-cols-1 gap-[var(--gutter)] lg:mt-20 lg:grid-cols-12">
                    <FeatureCard title={features.dashboard.title} text={features.dashboard.text} className="lg:col-span-7 lg:row-span-2">
                        <div className="notch px-grid grid gap-4 bg-l2-alice p-4 sm:grid-cols-[auto_1fr] sm:p-6" aria-hidden="true">
                            <div className="notch flex flex-col items-center justify-center bg-l2-royal px-6 py-5 text-white">
                                <span className="l2-pixel">Level</span>
                                <span className="l2-display mt-1 text-[3.5rem]">B1</span>
                            </div>
                            <dl className="grid grid-cols-2 gap-3">
                                {stats.map(([label, value]) => (
                                    <div key={label} className="notch bg-white px-4 py-3">
                                        <dt className="l2-pixel text-l2-muted">{label}</dt>
                                        <dd className="l2-title mt-1 flex items-center gap-2 text-2xl font-extrabold">
                                            {value}
                                            {label === 'Daily streak' && <Pixel sprite={flame} scale={0.6} style={{ width: 18, height: 24 }} />}
                                        </dd>
                                    </div>
                                ))}
                            </dl>
                            <ActivityCalendar className="sm:col-span-2" />
                        </div>
                    </FeatureCard>

                    <FeatureCard title={features.resume.title} text={features.resume.text} className="lg:col-span-5">
                        <div className="notch flex items-center gap-4 bg-l2-alice p-4" aria-hidden="true">
                            <Pixel sprite={book} style={{ width: 48, height: 30 }} />
                            <div className="min-w-0 flex-1">
                                <p className="l2-pixel text-l2-muted">Reading · Lesson 4</p>
                                <p className="l2-title truncate">Finding the main idea</p>
                                <ProgressBar value={0.6} className="mt-3 bg-white" />
                            </div>
                            <span className="l2-pixel shrink-0 text-l2-royal">Continue ▸</span>
                        </div>
                    </FeatureCard>

                    <FeatureCard title={features.progress.title} text={features.progress.text} className="lg:col-span-5">
                        <ul className="space-y-3">
                            {features.progress.bars.map((bar) => (
                                <li key={bar.label} className="grid grid-cols-[7.5rem_1fr_3rem] items-center gap-3 text-[0.9375rem]">
                                    <span>{bar.label}</span>
                                    <ProgressBar value={bar.value} />
                                    <span className="l2-pixel text-right">{Math.round(bar.value * 100)}%</span>
                                </li>
                            ))}
                        </ul>
                    </FeatureCard>

                    <FeatureCard title={features.subscription.title} text={features.subscription.text} className="lg:col-span-5">
                        <div aria-hidden="true">
                            <div className="flex items-baseline justify-between">
                                <span className="l2-display text-[2.5rem]">18</span>
                                <span className="l2-pixel text-l2-muted">days left of 30</span>
                            </div>
                            <div data-fill-grid className="mt-3 grid grid-cols-[repeat(15,minmax(0,1fr))] gap-1">
                                {Array.from({ length: 30 }, (_, i) => (
                                    <span key={i} className="h-3" style={{ background: i < 18 ? 'var(--royal)' : 'var(--alice)' }} />
                                ))}
                            </div>
                            <p className="mt-5 flex items-center gap-3 text-[0.9375rem]">
                                <Pixel sprite={bell} style={{ width: 20, height: 18 }} />6 materials left · practice due today
                            </p>
                        </div>
                    </FeatureCard>

                    <FeatureCard title={features.sequence.title} text={features.sequence.text} className="lg:col-span-7">
                        <ol className="flex flex-wrap items-center gap-2" aria-label="Lesson sequence example: lessons 1 and 2 done, lesson 3 in progress, lessons 4 and 5 locked">
                            {[1, 2, 3, 4, 5].map((n) => {
                                const done = n < 3;
                                const current = n === 3;

                                return (
                                    <li key={n} className="flex items-center gap-2" aria-hidden="true">
                                        <span
                                            className={cn(
                                                'notch flex h-16 w-[4.5rem] flex-col items-center justify-center gap-1.5',
                                                done && 'bg-l2-royal text-white',
                                                current && 'px-outline bg-white',
                                                !done && !current && 'bg-l2-alice',
                                            )}
                                        >
                                            <span className="l2-pixel">L{n}</span>
                                            {done && <Pixel sprite={check} style={{ width: 16, height: 12 }} />}
                                            {current && (
                                                <span className="flex gap-1">
                                                    {[0, 1, 2].map((q) => (
                                                        <span key={q} className="size-2.5 border-2 border-l2-indigo" style={{ background: q < 2 ? 'var(--royal)' : '#fff' }} />
                                                    ))}
                                                </span>
                                            )}
                                            {!done && !current && <Pixel sprite={lock} style={{ width: 16, height: 18 }} />}
                                        </span>
                                        {n < 5 && <span className="h-1 w-3 bg-l2-indigo/30" />}
                                    </li>
                                );
                            })}
                        </ol>
                    </FeatureCard>
                </div>
            </Container>
        </section>
    );
}
