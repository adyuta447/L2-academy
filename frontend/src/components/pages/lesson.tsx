import { BackLink } from "@/components/atoms/back-link";
import { Pixel } from "@/components/atoms/pixel";
import { check } from "@/components/atoms/pixel-art";
import { StatusTag } from "@/components/atoms/status-tag";
import { PageIntro } from "@/components/molecules/page-intro";
import { LessonArticle } from "@/components/organisms/lesson-article";
import { LessonQuiz } from "@/components/organisms/lesson-quiz";
import { LessonVideo } from "@/components/organisms/lesson-video";
import { AppPage } from "@/components/templates/app-page";
import { skills } from "@/lib/learn/skills";
import { learn, learnMaterial } from "@/routes";
import type {
    Lesson as LessonData,
    LessonQuizQuestion,
} from "@/types/learn";

interface LessonProps {
    lesson: LessonData;
    questions?: LessonQuizQuestion[];
}

export default function Lesson({ lesson, questions }: LessonProps) {
    return (
        <AppPage innerClassName="grid grid-cols-[minmax(0,1fr)] gap-8">
            <BackLink href={learn(lesson.level)}>
                All {lesson.level} lessons
            </BackLink>

            <PageIntro
                eyebrow={`${lesson.level}, lesson ${lesson.position}`}
                title={`${lesson.title}.`}
                lead={lesson.intro}
            >
                <div className="mt-4 flex flex-wrap gap-2">
                    <StatusTag tone="royal">
                        {skills[lesson.skill].label}
                    </StatusTag>
                    <StatusTag tone="alice">{lesson.minutes} min</StatusTag>
                    {lesson.done && (
                        <StatusTag tone="turquoise">
                            <Pixel
                                sprite={check}
                                style={{ width: 12, height: 12 }}
                            />
                            Done
                        </StatusTag>
                    )}
                </div>
            </PageIntro>

            {lesson.video.url && (
                <LessonVideo
                    key={lesson.id}
                    lessonId={lesson.id}
                    title={lesson.title}
                    video={lesson.video}
                />
            )}
            {(lesson.audio || lesson.sections.length > 0) && (
                <LessonArticle
                    audio={lesson.audio}
                    sections={lesson.sections}
                />
            )}
            {questions && (
                <LessonQuiz
                    key={`quiz-${lesson.id}`}
                    lessonId={lesson.id}
                    questions={questions}
                    finish={
                        lesson.next_id
                            ? {
                                  label: "Next lesson",
                                  href: learnMaterial(lesson.next_id),
                              }
                            : {
                                  label: `Back to ${lesson.level} lessons`,
                                  href: learn(lesson.level),
                              }
                    }
                />
            )}
        </AppPage>
    );
}
