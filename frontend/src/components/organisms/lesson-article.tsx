/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import type { Lesson } from '@/types/learn';

export function LessonArticle({ intro, audio, sections }: Pick<Lesson, 'intro' | 'audio' | 'sections'>) {
    return (
        <article className="notch-2 px-outline bg-white p-5 sm:p-8">
            <p className="max-w-[68ch] text-[1.125rem] font-semibold text-l2-indigo">{intro}</p>
            {audio && (
                <audio controls preload="metadata" src={audio} className="mt-6 w-full max-w-[68ch]">
                    Your browser cannot play this audio.
                </audio>
            )}
            {sections.map((section) => (
                <section key={section.heading} className="mt-8 border-t-2 border-[var(--line)] pt-6">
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
