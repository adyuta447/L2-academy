import Link from 'next/link';
import { Pixel } from '@/components/atoms/pixel';
import { arrowGlyph, check } from '@/components/atoms/pixel-art';
import { StatusTag } from '@/components/atoms/status-tag';
import { PageIntro } from '@/components/molecules/page-intro';
import { LessonArticle } from '@/components/organisms/lesson-article';
import { LessonQuiz } from '@/components/organisms/lesson-quiz';
import { AppPage } from '@/components/templates/app-page';
import { skills } from '@/lib/learn/skills';
import { learn } from '@/routes';
import type { Lesson as LessonData } from '@/types/learn';

export default function Lesson(lesson: LessonData) {
    return (
        <AppPage innerClassName="grid grid-cols-[minmax(0,1fr)] gap-8">
            <Link prefetch href={learn(lesson.level)} className="l2-link inline-flex items-center gap-2 justify-self-start text-[0.9375rem] font-semibold">
                <Pixel sprite={arrowGlyph} style={{ width: 12, height: 12, rotate: '180deg' }} />
                All {lesson.level} lessons
            </Link>

            <PageIntro eyebrow={`${lesson.level}, lesson ${lesson.position} of ${lesson.total}`} title={`${lesson.title}.`}>
                <div className="mt-4 flex flex-wrap gap-2">
                    <StatusTag tone="royal">{skills[lesson.skill].label}</StatusTag>
                    <StatusTag tone="alice">{lesson.minutes} min</StatusTag>
                    {lesson.done && (
                        <StatusTag tone="turquoise">
                            <Pixel sprite={check} style={{ width: 12, height: 12 }} />
                            Done
                        </StatusTag>
                    )}
                </div>
            </PageIntro>

            <LessonArticle intro={lesson.intro} audio={lesson.audio} sections={lesson.sections} />
            <LessonQuiz key={lesson.id} id={lesson.id} level={lesson.level} quiz={lesson.quiz} next_id={lesson.next_id} />
        </AppPage>
    );
}
