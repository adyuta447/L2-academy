/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { AudioPlayer } from '@/components/molecules/audio-player';
import type { Lesson } from '@/types/learn';

export function LessonArticle({ intro, audio, sections }: Partial<Pick<Lesson, 'intro'>> & Pick<Lesson, 'audio' | 'sections'>) {
    return (
        <article className="notch-2 px-outline bg-white p-5 sm:p-8">
            {intro && <p className="max-w-[68ch] text-[1.125rem] font-semibold text-l2-indigo">{intro}</p>}
            {audio && <AudioPlayer src={audio} className="mt-6 max-w-[68ch] first:mt-0" />}
            {sections.map((section) => (
                <section key={section.heading} className="mt-8 border-t-2 border-[var(--line)] pt-6 first:mt-0 first:border-t-0 first:pt-0">
                    <h2 className="l2-title text-[1.25rem] font-extrabold">{section.heading}</h2>
                    {section.body.map((paragraph) => (
                        <p key={paragraph} className="mt-3 max-w-[68ch] leading-relaxed">
                            {paragraph}
                        </p>
                    ))}
                </section>
            ))}
        </article>
    );
}
