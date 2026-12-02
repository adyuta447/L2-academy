import { BackLink } from '@/components/atoms/back-link';
import { StatusTag } from '@/components/atoms/status-tag';
import { PageIntro } from '@/components/molecules/page-intro';
import { LessonArticle } from '@/components/organisms/lesson-article';
import { QuizPanel } from '@/components/organisms/quiz-panel';
import { AppPage } from '@/components/templates/app-page';
import { api } from '@/lib/api/endpoints';
import { skills } from '@/lib/learn/skills';
import { practice, practiceShow } from '@/routes';
import type { PracticeSet as PracticeSetData } from '@/types/practice';

export default function PracticeSet(set: PracticeSetData) {
    return (
        <AppPage innerClassName="grid grid-cols-[minmax(0,1fr)] gap-8">
            <BackLink href={practice(set.level)}>All {set.level} practice sets</BackLink>

            <PageIntro eyebrow={`${set.level} practice, set ${set.position} of ${set.total}`} title={`${set.title}.`} lead={set.intro}>
                <div className="mt-4 flex flex-wrap gap-2">
                    <StatusTag tone="royal">{skills[set.skill].label}</StatusTag>
                    <StatusTag tone="alice">{set.questions.length} questions</StatusTag>
                    <StatusTag tone="alice">{set.minutes} min</StatusTag>
                    {set.best !== null && (
                        <StatusTag tone="turquoise">
                            Best {set.best} of {set.questions.length}
                        </StatusTag>
                    )}
                </div>
            </PageIntro>

            {(set.audio || set.sections.length > 0) && <LessonArticle audio={set.audio} sections={set.sections} />}
            <QuizPanel
                key={set.id}
                title="Questions"
                description="Pick one answer for each question, then check them to see why each answer is right."
                questions={set.questions}
                action={api.practice.check(set.id)}
                finish={set.next_id ? { label: 'Next set', href: practiceShow(set.next_id) } : { label: `Back to ${set.level} practice`, href: practice(set.level) }}
            />
        </AppPage>
    );
}
