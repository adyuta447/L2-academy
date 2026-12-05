import { BackLink } from '@/components/atoms/back-link';
import { Notice } from '@/components/atoms/notice';
import { StatusTag } from '@/components/atoms/status-tag';
import { DownloadButton } from '@/components/molecules/download-button';
import { PageIntro } from '@/components/molecules/page-intro';
import { LessonArticle } from '@/components/organisms/lesson-article';
import { PracticeQuiz } from '@/components/organisms/practice-quiz';
import { AppPage } from '@/components/templates/app-page';
import { plural } from '@/lib/dashboard/format';
import { api } from '@/lib/api/endpoints';
import { paragraphs } from '@/lib/learn/answers';
import { categories } from '@/lib/practice/categories';
import { practice } from '@/routes';
import type { PracticeSet as PracticeSetData } from '@/types/practice';

const leads: Record<PracticeSetData['skill'], string> = {
    listening: 'Play the audio as often as you need, then answer the questions. The transcript shows up after you check.',
    reading: 'Read the passage, then answer the questions. Each answer comes with an explanation once you check.',
    structure: 'Pick the word or phrase that completes each sentence correctly.',
    written_expression: 'Plan and write your answer to the prompt. It is not scored, so take it to your teacher or compare it with a model answer.',
    speaking: 'Speaking practice is coming soon.',
};

const passageHeading: Record<PracticeSetData['skill'], string> = {
    listening: 'Before you listen',
    reading: 'Passage',
    structure: 'Instructions',
    written_expression: 'Writing prompt',
    speaking: 'Prompt',
};

export default function PracticeSet(set: PracticeSetData) {
    const pdf = set.skill === 'structure' || set.skill === 'written_expression';

    return (
        <AppPage innerClassName="grid grid-cols-[minmax(0,1fr)] gap-8">
            <BackLink href={practice()}>All practice sets</BackLink>

            <PageIntro eyebrow={`${categories[set.skill].label} practice`} title={`${set.title}.`} lead={leads[set.skill]}>
                <div className="mt-4 flex flex-wrap items-center gap-2">
                    <StatusTag tone="royal">{categories[set.skill].label}</StatusTag>
                    {set.questions.length > 0 && <StatusTag tone="alice">{plural(set.questions.length, 'question')}</StatusTag>}
                    {pdf && (
                        <DownloadButton url={api.practice.export(set.id)} filename={`practice-${set.id}.pdf`}>
                            Download PDF
                        </DownloadButton>
                    )}
                </div>
            </PageIntro>

            {(set.audio_url || set.passage) && <LessonArticle audio={set.audio_url} sections={set.passage ? [{ heading: passageHeading[set.skill], body: paragraphs(set.passage) }] : []} />}

            {set.questions.length > 0 ? <PracticeQuiz key={set.id} setId={set.id} questions={set.questions} /> : !set.passage && <Notice>This set has no content yet.</Notice>}
        </AppPage>
    );
}
