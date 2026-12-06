'use client';

import Link from 'next/link';
import {
    ArrowLeft,
    BookOpen,
} from 'lucide-react';
import { useMemo, useState } from 'react';
import { Button } from '@/components/ui/button';
import { apiSrc } from '@/lib/api/base';
import { cn } from '@/lib/utils';
import { tryoutResult } from '@/routes';

interface AnswerOptionEval {
    label: string;
    text: string;
    is_correct: boolean;
    pick_count: number;
    pick_percentage: number;
}

interface EvaluationItem {
    question_id: number;
    section_id: number;
    number: number;
    part: string | null;
    question_type: string | null;
    stimulus_id: number | null;
    prompt: string;
    options: AnswerOptionEval[];
    your_answer: string | null;
    correct_answer: string;
    is_answered: boolean;
    is_correct: boolean;
    is_flagged: boolean;
    explanation: string | null;
    time_spent_seconds: number;
    p_value: number | null;
}

interface EvaluationStimulus {
    id: number;
    section_id: number;
    kind: string;
    title: string | null;
    passage: string | null;
    audio_url: string | null;
    transcript: string | null;
}

interface SectionTab {
    id: number;
    kind: string;
    title: string;
}

interface EvaluationProps {
    tryout: {
        id: number;
        code: string;
        title: string;
    };
    session: {
        token: string;
        total_score: number | null;
        correct_count: number;
        wrong_count: number;
        unanswered_count: number;
        total_questions: number;
    };
    sections: SectionTab[];
    stimuli: EvaluationStimulus[];
    items: EvaluationItem[];
}

export default function TryoutEvaluationPage({
    tryout,
    session,
    sections = [],
    stimuli = [],
    items: answers = [],
}: EvaluationProps) {
    const [selectedSubtestId, setSelectedSubtestId] = useState<number>(() => {
        if (typeof window !== 'undefined') {
            const params = new URLSearchParams(window.location.search);
            const querySubtest = params.get('section');
            if (querySubtest) {
                const found = sections.find((s) => s.id === Number(querySubtest));
                if (found) {
                    return found.id;
                }
            }
        }
        return sections[0]?.id ?? 0;
    });

    const [statusFilter, setStatusFilter] = useState<
        'all' | 'correct' | 'wrong' | 'unanswered'
    >('all');

    const handleSelectSubtest = (subId: number) => {
        setSelectedSubtestId(subId);
        const firstInSub = answers.find((a) => a.section_id === subId);
        if (firstInSub) {
            setActiveQuestionId(firstInSub.question_id);
        }
    };

    const currentSubtestAnswers = useMemo(() => {
        return answers.filter((item) => item.section_id === selectedSubtestId);
    }, [answers, selectedSubtestId]);

    const subtestStats = useMemo(() => {
        const correct = currentSubtestAnswers.filter((a) => a.is_correct).length;
        const unanswered = currentSubtestAnswers.filter((a) => !a.is_answered).length;
        const wrong = currentSubtestAnswers.length - correct - unanswered;
        return {
            total: currentSubtestAnswers.length,
            correct,
            wrong,
            unanswered,
        };
    }, [currentSubtestAnswers]);

    const filteredAnswers = useMemo(() => {
        return currentSubtestAnswers.filter((item) => {
            if (statusFilter === 'correct') {
                return item.is_correct;
            }
            if (statusFilter === 'wrong') {
                return item.is_answered && !item.is_correct;
            }
            if (statusFilter === 'unanswered') {
                return !item.is_answered;
            }
            return true;
        });
    }, [currentSubtestAnswers, statusFilter]);

    const [activeQuestionId, setActiveQuestionId] = useState<number | null>(
        () => filteredAnswers[0]?.question_id ?? answers[0]?.question_id ?? null,
    );

    const activeItem = useMemo(() => {
        return (
            filteredAnswers.find((a) => a.question_id === activeQuestionId) ??
            filteredAnswers[0] ??
            null
        );
    }, [activeQuestionId, filteredAnswers]);

    const activeStimulus = activeItem?.stimulus_id
        ? (stimuli.find((st) => st.id === activeItem.stimulus_id) ?? null)
        : null;

    return (
        <>
            <title>{`Pembahasan Soal • ${tryout.title} | L2 Academy`}</title>
            <div className="flex flex-1 flex-col gap-6 bg-[#F8FAFC] p-4 md:p-6 dark:bg-neutral-950">
                <div className="flex flex-col justify-between gap-4 rounded-2xl border border-slate-200 bg-white p-6 shadow-xs md:flex-row md:items-center dark:border-neutral-800 dark:bg-neutral-900">
                    <div className="space-y-1">
                        
                        <h1 className="text-xl font-extrabold text-slate-900 md:text-2xl dark:text-white">
                            {tryout.title}
                        </h1>
                    </div>

                    <div className="flex flex-wrap items-center gap-2">
                        <Button
                            asChild
                            variant="outline"
                            size="sm"
                            className="rounded-xl"
                        >
                            <Link href={tryoutResult(session.token)}>
                                <ArrowLeft className="mr-1.5 size-4" />
                                Grafik Skor
                            </Link>
                        </Button>
                    </div>
                </div>

                <div className="flex flex-col justify-between gap-3 rounded-2xl border border-slate-200 bg-white p-4 shadow-xs lg:flex-row lg:items-center dark:border-neutral-800 dark:bg-neutral-900">
                    <div className="flex flex-wrap items-center gap-1.5">
                        {sections.map((sub) => (
                            <button
                                key={sub.id}
                                type="button"
                                onClick={() => handleSelectSubtest(sub.id)}
                                className={cn(
                                    'rounded-xl px-3 py-1.5 text-xs font-bold transition-all',
                                    selectedSubtestId === sub.id
                                        ? 'bg-[#2563EB] text-white shadow-2xs'
                                        : 'bg-slate-100 text-slate-600 hover:bg-slate-200 dark:bg-neutral-800 dark:text-slate-300',
                                )}
                            >
                                {sub.title}
                            </button>
                        ))}
                    </div>

                    <div className="flex flex-wrap items-center gap-1.5">
                        {(
                            [
                                { id: 'all', label: `Semua (${subtestStats.total})` },
                                {
                                    id: 'correct',
                                    label: `Benar (${subtestStats.correct})`,
                                },
                                {
                                    id: 'wrong',
                                    label: `Salah (${subtestStats.wrong})`,
                                },
                                {
                                    id: 'unanswered',
                                    label: `Kosong (${subtestStats.unanswered})`,
                                },
                            ] as const
                        ).map((tab) => (
                            <button
                                key={tab.id}
                                type="button"
                                onClick={() => setStatusFilter(tab.id)}
                                className={cn(
                                    'rounded-lg border px-2.5 py-1 text-xs font-semibold transition-all',
                                    statusFilter === tab.id
                                        ? 'border-[#2563EB] bg-blue-50 text-[#2563EB] dark:bg-blue-950/40 dark:text-blue-300'
                                        : 'border-slate-200 text-slate-600 hover:bg-slate-50 dark:border-neutral-800 dark:text-neutral-400 dark:hover:bg-neutral-800',
                                )}
                            >
                                {tab.label}
                            </button>
                        ))}
                    </div>
                </div>

                <div className="grid gap-6 lg:grid-cols-12">
                    <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs lg:col-span-4 dark:border-neutral-800 dark:bg-neutral-900">
                        
                        <div className="grid grid-cols-5 gap-2">
                            {filteredAnswers.map((item) => {
                                const isCurrent =
                                    activeItem?.question_id ===
                                    item.question_id;

                                return (
                                    <button
                                        key={item.question_id}
                                        type="button"
                                        onClick={() =>
                                            setActiveQuestionId(
                                                item.question_id,
                                            )
                                        }
                                        className={cn(
                                            'flex h-11 flex-col items-center justify-center rounded-xl border font-mono text-xs font-bold transition-all',
                                            isCurrent &&
                                                'ring-2 ring-[#2563EB] ring-offset-2',
                                            item.is_correct
                                                ? 'border-emerald-500 bg-emerald-50 text-emerald-700'
                                                : item.is_answered
                                                  ? 'border-rose-400 bg-rose-50 text-rose-700'
                                                  : 'border-slate-200 bg-slate-100 text-slate-600',
                                        )}
                                    >
                                        <span>{item.number}</span>
                                    </button>
                                );
                            })}
                        </div>
                    </div>

                    <div className="lg:col-span-8">
                        {activeItem ? (
                            <div className="space-y-5 rounded-2xl border border-slate-200 bg-white p-6 shadow-xs md:p-8 dark:border-neutral-800 dark:bg-neutral-900">
                                

                                <div className="space-y-4">
                                    {activeStimulus?.audio_url && (
                                        <audio controls src={apiSrc(activeStimulus.audio_url)} className="w-full" />
                                    )}
                                    {activeStimulus?.passage && (
                                        <div className="rounded-xl border border-slate-200 bg-slate-50 p-4 text-base leading-relaxed whitespace-pre-line text-slate-800 dark:border-neutral-800 dark:bg-neutral-800/40 dark:text-slate-200">
                                            {activeStimulus.passage}
                                        </div>
                                    )}
                                    {activeStimulus?.transcript && (
                                        <details className="rounded-xl border border-slate-200 bg-slate-50 p-4 text-sm text-slate-700 dark:border-neutral-800 dark:bg-neutral-800/40 dark:text-slate-300">
                                            <summary className="cursor-pointer text-xs font-bold uppercase">Transkrip</summary>
                                            <p className="mt-2 whitespace-pre-line">{activeStimulus.transcript}</p>
                                        </details>
                                    )}

                                    <div className="text-base leading-relaxed font-medium text-slate-900 dark:text-white">
                                        {activeItem.prompt}
                                    </div>
                                </div>

                                <div className="space-y-2.5">
                                    {activeItem.options.map((opt) => {
                                        const isUserPick =
                                            activeItem.your_answer === opt.label;
                                        const isKey = opt.is_correct;

                                        return (
                                            <div
                                                key={opt.label}
                                                className={cn(
                                                    'flex items-start justify-between gap-4 rounded-xl border p-4 text-sm',
                                                    isKey
                                                        ? 'border-2 border-emerald-500 bg-emerald-50/60'
                                                        : isUserPick
                                                          ? 'border-2 border-rose-400 bg-rose-50/60'
                                                          : 'border-slate-200 bg-white',
                                                )}
                                            >
                                                <div className="flex items-start gap-3">
                                                    <span
                                                        className={cn(
                                                            'flex size-7 shrink-0 items-center justify-center rounded-lg font-mono text-xs font-extrabold',
                                                            isKey
                                                                ? 'bg-emerald-600 text-white'
                                                                : isUserPick
                                                                  ? 'bg-rose-600 text-white'
                                                                  : 'bg-slate-100 text-slate-700',
                                                        )}
                                                    >
                                                        {opt.label}
                                                    </span>
                                                    <div>
                                                        <p className="font-medium text-slate-900">
                                                            {opt.text}
                                                        </p>
                                                        <div className="mt-1 flex flex-wrap gap-2 text-[11px] font-bold">
                                                            {isKey && (
                                                                <span className="text-emerald-700">
                                                                    ✓ Kunci Jawaban
                                                                </span>
                                                            )}
                                                            {isUserPick && (
                                                                <span
                                                                    className={
                                                                        isKey
                                                                            ? 'text-emerald-700'
                                                                            : 'text-rose-600'
                                                                    }
                                                                >
                                                                    • Pilihan Anda
                                                                </span>
                                                            )}
                                                        </div>
                                                    </div>
                                                </div>

                                                <span className="shrink-0 rounded-md bg-slate-100 px-2 py-0.5 font-mono text-[11px] font-semibold text-slate-600">
                                                    {opt.pick_percentage}% peserta
                                                </span>
                                            </div>
                                        );
                                    })}
                                </div>

                                <div className="rounded-2xl border border-blue-200 bg-[#EFF6FF]/70 p-5 dark:border-blue-900/50 dark:bg-blue-950/30">
                                    <div className="mb-2 flex items-center gap-2 text-xs font-extrabold tracking-wider text-[#2563EB] uppercase">
                                        Pembahasan
                                    </div>
                                    <p className="text-sm leading-relaxed whitespace-pre-line text-slate-800 dark:text-slate-200">
                                        {activeItem.explanation ||
                                            `Kunci jawaban yang tepat adalah ${activeItem.correct_answer}.`}
                                    </p>
                                </div>
                            </div>
                        ) : (
                            <div className="rounded-2xl border border-slate-200 bg-white p-12 text-center">
                                <BookOpen className="mx-auto mb-3 size-8 text-slate-400" />
                                <p className="text-sm font-semibold text-slate-700">
                                    Tidak ada soal yang sesuai dengan filter ini.
                                </p>
                            </div>
                        )}
                    </div>
                </div>
            </div>
        </>
    );
}

