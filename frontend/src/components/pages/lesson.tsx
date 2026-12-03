import { BackLink } from "@/components/atoms/back-link";
import { Pixel } from "@/components/atoms/pixel";
import { check } from "@/components/atoms/pixel-art";
import { StatusTag } from "@/components/atoms/status-tag";
import { PageIntro } from "@/components/molecules/page-intro";
import { LessonArticle } from "@/components/organisms/lesson-article";
import { QuizPanel } from "@/components/organisms/quiz-panel";
import { AppPage } from "@/components/templates/app-page";
import { api } from "@/lib/api/endpoints";
import { skills } from "@/lib/learn/skills";
import { learn, learnMaterial } from "@/routes";
import type { Lesson as LessonData } from "@/types/learn";

export default function Lesson(lesson: LessonData) {
    return (
        <AppPage innerClassName="grid grid-cols-[minmax(0,1fr)] gap-8">
            <BackLink href={learn(lesson.level)}>
                All {lesson.level} lessons
            </BackLink>

            <PageIntro
                eyebrow={`${lesson.level}, lesson ${lesson.position} of ${lesson.total}`}
                title={`${lesson.title}.`}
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

            <LessonArticle
                intro={lesson.intro}
                audio={lesson.audio}
                sections={lesson.sections}
            />
            <QuizPanel
                key={lesson.id}
                title="Check your understanding"
                description={`${lesson.quiz.length} quick questions. Finish them to complete this lesson.`}
                questions={lesson.quiz}
                action={api.learn.quiz(lesson.id)}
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
        </AppPage>
    );
}
