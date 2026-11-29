'use client';

import Image from 'next/image';
import { useVisit } from '@/hooks/use-visit';
import { apiRequest } from '@/lib/api/request';
import { useUser } from '@/hooks/use-user';
import {
    AlertTriangle,
    ArrowLeft,
    ArrowRight,
    CheckCircle2,
    Clock,
    Flag,
    GraduationCap,
    Layers,
    Lock,
    Send,
    ShieldAlert,
    SkipForward,
    UserCheck,
} from 'lucide-react';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';
import { api } from '@/lib/api/endpoints';

interface AnswerOption {
    id: number;
    label: string;
    answer: string;
}

interface ExamQuestion {
    id: number;
    index: number;
    question_number: number;
    stimulus: string | null;
    question: string;
    type: 'multiple-choice' | 'complex-multiple-choice' | 'short-answer';
    difficulty: 'easy' | 'medium' | 'hard';
    subtest_id: number;
    subtest_title: string;
    subtest_short_label: string;
    subtest_category: string;
    answers: AnswerOption[];
    saved_answer_id: number | null;
    saved_text: string | null;
    is_flagged: boolean;
    time_spent_seconds: number;
    is_answered: boolean;
}

interface SubtestReadonlyStep {
    id: number;
    sequence_number: number;
    title: string;
    short_label: string;
    category: string;
    duration_minutes: number;
    status: 'locked' | 'active' | 'upcoming';
}

interface NextSubtestPreview {
    id: number;
    subtest_type: string;
    title: string;
    short_label: string;
    category: string;
    duration_minutes: number;
    question_count: number;
    sequence_number: number;
}

interface ExamProps {
    tryout: {
        id: number;
        code: string;
        title: string;
        description: string | null;
    };
    session: {
        token: string;
        status: string;
        subtest_order_mode: 'sequential' | 'random';
        current_subtest_index: number;
        total_subtests: number;
        current_question_index: number;
    };
    active_subtest: {
        id: number;
        subtest_type: string;
        title: string;
        short_label: string;
        category: string;
        duration_minutes: number;
        allocated_seconds: number;
        remaining_seconds: number;
        sequence_number: number;
        total_subtests: number;
    };
    next_subtest: NextSubtestPreview | null;
    subtest_readonly_sequence: SubtestReadonlyStep[];
    questions: ExamQuestion[];
}

interface LocalQuestionState {
    answer_id: number | null;
    text_answer: string;
    is_flagged: boolean;
    time_spent_seconds: number;
}

function formatTimer(totalSeconds: number): string {
    const safe = Math.max(0, Math.floor(totalSeconds));
    const mins = Math.floor(safe / 60);
    const secs = safe % 60;
    return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`;
}

export default function TryoutExam({
    tryout,
    session,
    active_subtest,
    next_subtest,
    subtest_readonly_sequence = [],
    questions = [],
}: ExamProps) {
    const user = useUser();
    const visit = useVisit();

    const [currentIdx, setCurrentIdx] = useState<number>(() => {
        if (questions.length === 0) {
            return 0;
        }
        return Math.min(
            Math.max(0, session.current_question_index || 0),
            questions.length - 1,
        );
    });

    const [localStates, setLocalStates] = useState<
        Record<number, LocalQuestionState>
    >(() => {
        const map: Record<number, LocalQuestionState> = {};
        for (const q of questions) {
            map[q.id] = {
                answer_id: q.saved_answer_id ?? null,
                text_answer: q.saved_text ?? '',
                is_flagged: Boolean(q.is_flagged),
                time_spent_seconds: q.time_spent_seconds ?? 0,
            };
        }
        return map;
    });

    useEffect(() => {
        const map: Record<number, LocalQuestionState> = {};
        for (const q of questions) {
            map[q.id] = {
                answer_id: q.saved_answer_id ?? null,
                text_answer: q.saved_text ?? '',
                is_flagged: Boolean(q.is_flagged),
                time_spent_seconds: q.time_spent_seconds ?? 0,
            };
        }
        setLocalStates(map);
        setCurrentIdx(0);
        setRemainingSeconds(active_subtest.remaining_seconds);
        setIsTransitionBreak(false);
        setTransitionCountdown(10);
        setShowConfirmEndSubtest(false);
    }, [active_subtest.id, active_subtest.remaining_seconds, questions]);

    const [remainingSeconds, setRemainingSeconds] = useState<number>(
        active_subtest.remaining_seconds,
    );
    const [syncStatus, setSyncStatus] = useState<'idle' | 'saving' | 'saved'>(
        'saved',
    );

    const [isTransitionBreak, setIsTransitionBreak] = useState<boolean>(false);
    const [transitionCountdown, setTransitionCountdown] = useState<number>(10);
    const [isSubmittingTransition, setIsSubmittingTransition] =
        useState<boolean>(false);
    const [showConfirmEndSubtest, setShowConfirmEndSubtest] =
        useState<boolean>(false);

    const [cheatStrikes, setCheatStrikes] = useState<number>(0);
    const [showCheatWarning, setShowCheatWarning] = useState<boolean>(false);

    const activeQuestion = questions[currentIdx] ?? null;
    const activeState = activeQuestion
        ? (localStates[activeQuestion.id] ?? {
              answer_id: null,
              text_answer: '',
              is_flagged: false,
              time_spent_seconds: 0,
          })
        : null;

    const localStatesRef = useRef(localStates);
    localStatesRef.current = localStates;

    const persistAnswerToServer = useCallback(
        async (
            questionId: number,
            nextState: LocalQuestionState,
            questionIndex: number,
        ) => {
            setSyncStatus('saving');
            try {
                const result = await apiRequest('post', api.exams.answer(session.token), {
                    question_id: questionId,
                    answer_id: nextState.answer_id,
                    text_answer: nextState.text_answer || null,
                    is_flagged: nextState.is_flagged,
                    time_spent_seconds: nextState.time_spent_seconds,
                    current_index: questionIndex,
                });
                setSyncStatus(result.ok ? 'saved' : 'idle');
            } catch {
                setSyncStatus('idle');
            }
        },
        [session.token],
    );

    const buildBatchPayload = useCallback(() => {
        const answersList = Object.entries(localStatesRef.current).map(
            ([qId, st]) => ({
                question_id: Number(qId),
                answer_id: st.answer_id,
                text_answer: st.text_answer || null,
                is_flagged: st.is_flagged,
                time_spent_seconds: st.time_spent_seconds,
            }),
        );

        return { answers: answersList };
    }, []);

    const advanceToNextSubtestOrFinish = useCallback(() => {
        if (isSubmittingTransition) {
            return;
        }
        setIsSubmittingTransition(true);

        const payload = buildBatchPayload();

        if (next_subtest) {
            void visit('post', api.exams.nextSubtest(session.token), payload, {
                onFinish: () => setIsSubmittingTransition(false),
            });
        } else {
            void visit('post', api.exams.finish(session.token), payload, {
                onFinish: () => setIsSubmittingTransition(false),
            });
        }
    }, [
        buildBatchPayload,
        isSubmittingTransition,
        next_subtest,
        session.token,
        visit,
    ]);

    useEffect(() => {
        if (isTransitionBreak || isSubmittingTransition) {
            return;
        }

        const interval = window.setInterval(() => {
            setRemainingSeconds((prev) => {
                if (prev <= 1) {
                    window.clearInterval(interval);
                    if (next_subtest) {
                        setIsTransitionBreak(true);
                        setTransitionCountdown(10);
                    } else {
                        advanceToNextSubtestOrFinish();
                    }
                    return 0;
                }
                return prev - 1;
            });

            if (activeQuestion) {
                setLocalStates((prev) => {
                    const current = prev[activeQuestion.id];
                    if (!current) {
                        return prev;
                    }
                    return {
                        ...prev,
                        [activeQuestion.id]: {
                            ...current,
                            time_spent_seconds: current.time_spent_seconds + 1,
                        },
                    };
                });
            }
        }, 1000);

        return () => window.clearInterval(interval);
    }, [
        activeQuestion,
        advanceToNextSubtestOrFinish,
        isSubmittingTransition,
        isTransitionBreak,
        next_subtest,
    ]);

    useEffect(() => {
        if (!isTransitionBreak) {
            return;
        }

        const timer = window.setInterval(() => {
            setTransitionCountdown((prev) => {
                if (prev <= 1) {
                    window.clearInterval(timer);
                    advanceToNextSubtestOrFinish();
                    return 0;
                }
                return prev - 1;
            });
        }, 1000);

        return () => window.clearInterval(timer);
    }, [advanceToNextSubtestOrFinish, isTransitionBreak]);

    useEffect(() => {
        const handleVisibilityChange = () => {
            if (document.hidden && !isSubmittingTransition) {
                setCheatStrikes((prev) => {
                    const nextStrike = prev + 1;
                    if (nextStrike >= 2) {
                        void visit('post', api.exams.finish(session.token), buildBatchPayload());
                    } else {
                        setShowCheatWarning(true);
                    }
                    return nextStrike;
                });
            }
        };

        document.addEventListener('visibilitychange', handleVisibilityChange);
        return () =>
            document.removeEventListener(
                'visibilitychange',
                handleVisibilityChange,
            );
    }, [buildBatchPayload, isSubmittingTransition, session.token, visit]);

    const handleSelectOption = (answerId: number | null) => {
        if (!activeQuestion || !activeState) {
            return;
        }
        const updated: LocalQuestionState = {
            ...activeState,
            answer_id: answerId,
        };
        setLocalStates((prev) => ({
            ...prev,
            [activeQuestion.id]: updated,
        }));
        void persistAnswerToServer(activeQuestion.id, updated, currentIdx);
    };

    const handleToggleFlag = () => {
        if (!activeQuestion || !activeState) {
            return;
        }
        const updated: LocalQuestionState = {
            ...activeState,
            is_flagged: !activeState.is_flagged,
        };
        setLocalStates((prev) => ({
            ...prev,
            [activeQuestion.id]: updated,
        }));
        void persistAnswerToServer(activeQuestion.id, updated, currentIdx);
    };

    const stats = useMemo(() => {
        let answered = 0;
        let flagged = 0;
        for (const q of questions) {
            const st = localStates[q.id];
            const hasAns =
                q.type === 'short-answer'
                    ? Boolean(st?.text_answer?.trim())
                    : st?.answer_id !== null && st?.answer_id !== undefined;
            if (st?.is_flagged) {
                flagged++;
            }
            if (hasAns) {
                answered++;
            }
        }
        return {
            answered,
            flagged,
            unanswered: Math.max(0, questions.length - answered),
        };
    }, [localStates, questions]);

    const handleTriggerEndSubtest = () => {
        setShowConfirmEndSubtest(false);
        if (next_subtest) {
            setIsTransitionBreak(true);
            setTransitionCountdown(10);
        } else {
            advanceToNextSubtestOrFinish();
        }
    };

    const timerUrgent = remainingSeconds <= 60;
    const timerWarning = remainingSeconds > 60 && remainingSeconds <= 300;

    const circleRadius = 48;
    const circleCircumference = 2 * Math.PI * circleRadius;
    const strokeDashoffset =
        circleCircumference -
        (transitionCountdown / 10) * circleCircumference;

    return (
        <>
            <title>{`${active_subtest.short_label} • ${tryout.title} | L2 Academy`}</title>

            <div className="min-h-screen bg-[#F8FAFC] text-[#0F172A] select-none">
                <header className="sticky top-0 z-30 border-b border-[#E2E8F0] bg-white shadow-2xs">
                    <div className="mx-auto flex h-16 max-w-[1440px] items-center justify-between gap-4 px-4 lg:px-6">
                        <div className="flex min-w-0 items-center gap-3">
                            <div className="flex size-10 shrink-0 items-center justify-center rounded-xl bg-[#2563EB] text-white shadow-xs">
                                <GraduationCap className="size-5" />
                            </div>
                            <div className="min-w-0">
                                <div className="flex items-center gap-2">
                                    <span className="rounded bg-blue-50 px-2 py-0.5 font-mono text-[11px] font-bold text-[#2563EB]">
                                        Subtes {active_subtest.sequence_number}/
                                        {active_subtest.total_subtests}
                                    </span>
                                    <span className="hidden text-xs font-medium text-slate-500 sm:inline">
                                        {active_subtest.category}
                                    </span>
                                </div>
                                <h1 className="truncate text-sm font-bold text-slate-900 sm:text-base">
                                    {active_subtest.title}
                                </h1>
                            </div>
                        </div>

                        <div className="hidden items-center gap-1.5 xl:flex">
                            {subtest_readonly_sequence.map((step) => {
                                const isActive = step.status === 'active';
                                const isLocked = step.status === 'locked';
                                return (
                                    <div
                                        key={step.id}
                                        title={`${step.sequence_number}. ${step.title} (${step.status === 'active' ? 'Sedang Dikerjakan' : step.status === 'locked' ? 'Terkunci Permanen' : 'Menunggu Giliran'})`}
                                        className={cn(
                                            'inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1 text-xs font-bold transition-all',
                                            isActive
                                                ? 'border-[#2563EB] bg-[#2563EB] text-white shadow-2xs'
                                                : isLocked
                                                  ? 'border-slate-200 bg-slate-100 text-slate-400'
                                                  : 'border-slate-200 bg-white text-slate-500',
                                        )}
                                    >
                                        {!isActive && (
                                            <Lock className="size-3 shrink-0" />
                                        )}
                                        <span>{step.short_label}</span>
                                    </div>
                                );
                            })}
                        </div>

                        <div className="flex shrink-0 items-center gap-3">
                            <div
                                className={cn(
                                    'flex items-center gap-2 rounded-xl border px-3.5 py-1.5 font-mono text-base font-extrabold transition-colors',
                                    timerUrgent
                                        ? 'animate-pulse border-rose-300 bg-rose-50 text-rose-600'
                                        : timerWarning
                                          ? 'border-amber-300 bg-amber-50 text-amber-700'
                                          : 'border-blue-200 bg-[#EFF6FF] text-[#2563EB]',
                                )}
                            >
                                <Clock className="size-4" />
                                <span>{formatTimer(remainingSeconds)}</span>
                            </div>

                            <Button
                                type="button"
                                onClick={() => setShowConfirmEndSubtest(true)}
                                className="rounded-xl bg-[#2563EB] text-xs font-bold text-white hover:bg-[#1D4ED8] sm:text-sm"
                            >
                                {next_subtest
                                    ? 'Selesaikan Subtes'
                                    : 'Kumpulkan Ujian'}
                            </Button>
                        </div>
                    </div>
                </header>

                <main className="mx-auto grid max-w-[1440px] grid-cols-1 gap-6 p-4 lg:grid-cols-12 lg:p-6">
                    <aside className="space-y-5 lg:col-span-4">
                        <div className="rounded-2xl border border-[#E2E8F0] bg-white p-5 shadow-2xs">
                            <div className="flex items-center gap-3.5">
                                {user.avatar ? (
                                    <Image
                                        src={user.avatar}
                                        alt={user.name}
                                        width={48}
                                        height={48}
                                        unoptimized
                                        className="size-12 shrink-0 rounded-2xl border border-slate-200 object-cover"
                                    />
                                ) : (
                                    <div className="flex size-12 shrink-0 items-center justify-center rounded-2xl bg-[#EFF6FF] text-lg font-extrabold text-[#2563EB]">
                                        {user.name
                                            .split(' ')
                                            .map((n) => n[0])
                                            .join('')
                                            .slice(0, 2)
                                            .toUpperCase()}
                                    </div>
                                )}
                                <div className="min-w-0 flex-1">
                                    <div className="flex items-center gap-1.5">
                                        <UserCheck className="size-3.5 text-[#2563EB]" />
                                        <span className="text-[11px] font-bold tracking-wider text-[#2563EB] uppercase">
                                            Peserta UTBK-SNBT
                                        </span>
                                    </div>
                                    <h2 className="truncate text-base font-bold text-slate-900">
                                        {user.name}
                                    </h2>
                                    <p className="truncate text-xs text-slate-500">
                                        {user.school_name
                                            ? `${user.school_type ? `[${user.school_type}] ` : ''}${user.school_name}`
                                            : user.email}
                                    </p>
                                </div>
                            </div>

                            <div className="mt-4 grid grid-cols-2 gap-2.5 border-t border-slate-100 pt-3.5 text-xs">
                                <div className="rounded-xl bg-[#F8FAFC] p-2.5">
                                    <span className="block text-[10px] font-semibold text-slate-400 uppercase">
                                        Target PTN (Pil. 1 & 2)
                                    </span>
                                    <span className="mt-0.5 block truncate font-bold text-slate-800">
                                        {user.target_ptn ||
                                            'Universitas Indonesia'}
                                    </span>
                                    {user.target_ptn_2 && (
                                        <span className="block truncate text-[11px] text-slate-500">
                                            2: {user.target_ptn_2}
                                        </span>
                                    )}
                                </div>
                                <div className="rounded-xl bg-[#F8FAFC] p-2.5">
                                    <span className="block text-[10px] font-semibold text-slate-400 uppercase">
                                        Urutan Subtes
                                    </span>
                                    <span className="mt-0.5 block font-bold text-[#2563EB]">
                                        {session.subtest_order_mode === 'random'
                                            ? 'Acak (Random)'
                                            : 'Berurutan Resmi'}
                                    </span>
                                </div>
                            </div>
                        </div>

                        <div className="rounded-2xl border border-[#E2E8F0] bg-white p-5 shadow-2xs">
                            <div className="mb-3 flex items-center justify-between">
                                <div>
                                    <h3 className="text-sm font-bold text-slate-900">
                                        Navigasi Nomor Soal ({active_subtest.short_label})
                                    </h3>
                                    <p className="text-[11px] text-slate-500">
                                        Subtes lain terkunci selama subtes ini berlangsung
                                    </p>
                                </div>
                                <span className="rounded-lg bg-slate-100 px-2.5 py-1 font-mono text-xs font-bold text-slate-700">
                                    {stats.answered}/{questions.length}
                                </span>
                            </div>

                            <div className="grid grid-cols-5 gap-2.5">
                                {questions.map((q, idx) => {
                                    const st = localStates[q.id];
                                    const isAnswered =
                                        q.type === 'short-answer'
                                            ? Boolean(st?.text_answer?.trim())
                                            : st?.answer_id !== null &&
                                              st?.answer_id !== undefined;
                                    const isFlagged = Boolean(st?.is_flagged);
                                    const isCurrent = idx === currentIdx;

                                    return (
                                        <button
                                            key={q.id}
                                            type="button"
                                            onClick={() => setCurrentIdx(idx)}
                                            className={cn(
                                                'flex h-11 items-center justify-center rounded-xl border font-mono text-sm font-bold transition-all',
                                                isCurrent &&
                                                    'ring-2 ring-[#2563EB] ring-offset-2',
                                                isFlagged
                                                    ? 'border-[#F59E0B] bg-[#F59E0B] text-white'
                                                    : isAnswered
                                                      ? 'border-[#2563EB] bg-[#2563EB] text-white'
                                                      : 'border-[#CBD5E1] bg-[#F1F5F9] text-slate-700 hover:border-blue-300 hover:bg-blue-50/50',
                                            )}
                                        >
                                            {idx + 1}
                                        </button>
                                    );
                                })}
                            </div>

                            <div className="mt-4 grid grid-cols-3 gap-2 border-t border-slate-100 pt-3.5 text-[11px] font-semibold text-slate-600">
                                <div className="flex items-center gap-1.5">
                                    <span className="size-3 rounded bg-[#2563EB]" />
                                    <span>Dijawab ({stats.answered})</span>
                                </div>
                                <div className="flex items-center gap-1.5">
                                    <span className="size-3 rounded bg-[#F59E0B]" />
                                    <span>Ragu ({stats.flagged})</span>
                                </div>
                                <div className="flex items-center gap-1.5">
                                    <span className="size-3 rounded border border-[#CBD5E1] bg-[#F1F5F9]" />
                                    <span>Kosong ({stats.unanswered})</span>
                                </div>
                            </div>
                        </div>
                    </aside>

                    <section className="lg:col-span-8">
                        {activeQuestion && activeState ? (
                            <div className="flex min-h-[580px] flex-col justify-between rounded-2xl border border-[#E2E8F0] bg-white p-6 shadow-2xs md:p-8">
                                <div className="space-y-6">
                                    <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-4">
                                        <div className="flex items-center gap-2.5">
                                            <span className="rounded-xl bg-[#2563EB] px-3.5 py-1.5 font-mono text-sm font-extrabold text-white">
                                                Soal No. {currentIdx + 1}
                                            </span>
                                            <span className="rounded-lg bg-blue-50 px-2.5 py-1 text-xs font-semibold text-[#2563EB]">
                                                {active_subtest.title}
                                            </span>
                                        </div>

                                        <div className="flex items-center gap-2 text-xs text-slate-500">
                                            <CheckCircle2
                                                className={cn(
                                                    'size-4',
                                                    syncStatus === 'saving'
                                                        ? 'animate-spin text-amber-500'
                                                        : 'text-emerald-600',
                                                )}
                                            />
                                            <span>
                                                {syncStatus === 'saving'
                                                    ? 'Menyimpan jawaban...'
                                                    : 'Tersimpan otomatis'}
                                            </span>
                                        </div>
                                    </div>

                                    <div className="space-y-4">
                                        {activeQuestion.stimulus && (
                                            <div className="text-base leading-relaxed whitespace-pre-line text-slate-800">
                                                {activeQuestion.stimulus}
                                            </div>
                                        )}

                                        <div className="text-base leading-relaxed font-medium text-slate-900">
                                            {activeQuestion.question}
                                        </div>
                                    </div>

                                    {activeQuestion.type === 'short-answer' ? (
                                        <div className="space-y-2 pt-2">
                                            <label className="block text-xs font-bold text-slate-600 uppercase">
                                                Ketik Jawaban Singkat Anda:
                                            </label>
                                            <input
                                                type="text"
                                                value={activeState.text_answer}
                                                onChange={(e) => {
                                                    const updated: LocalQuestionState =
                                                        {
                                                            ...activeState,
                                                            text_answer:
                                                                e.target.value,
                                                        };
                                                    setLocalStates((prev) => ({
                                                        ...prev,
                                                        [activeQuestion.id]:
                                                            updated,
                                                    }));
                                                }}
                                                onBlur={() =>
                                                    void persistAnswerToServer(
                                                        activeQuestion.id,
                                                        activeState,
                                                        currentIdx,
                                                    )
                                                }
                                                placeholder="Masukkan jawaban..."
                                                className="w-full max-w-md rounded-xl border border-slate-300 px-4 py-3 text-sm font-semibold focus:border-[#2563EB] focus:outline-none"
                                            />
                                        </div>
                                    ) : (
                                        <div className="space-y-3 pt-1">
                                            {activeQuestion.answers.map(
                                                (option) => {
                                                    const isSelected =
                                                        activeState.answer_id ===
                                                        option.id;

                                                    return (
                                                        <button
                                                            key={option.id}
                                                            type="button"
                                                            onClick={() =>
                                                                handleSelectOption(
                                                                    option.id,
                                                                )
                                                            }
                                                            className={cn(
                                                                'flex w-full items-start gap-3.5 rounded-xl border p-4 text-left transition-all',
                                                                isSelected
                                                                    ? 'border-2 border-[#2563EB] bg-[#EFF6FF] shadow-2xs'
                                                                    : 'border-[#E2E8F0] bg-white hover:border-blue-300 hover:bg-slate-50/70',
                                                            )}
                                                        >
                                                            <span
                                                                className={cn(
                                                                    'flex size-8 shrink-0 items-center justify-center rounded-lg font-mono text-sm font-extrabold transition-colors',
                                                                    isSelected
                                                                        ? 'bg-[#2563EB] text-white'
                                                                        : 'bg-slate-100 text-slate-700',
                                                                )}
                                                            >
                                                                {option.label}
                                                            </span>
                                                            <span
                                                                className={cn(
                                                                    'pt-1 text-sm leading-relaxed',
                                                                    isSelected
                                                                        ? 'font-semibold text-slate-900'
                                                                        : 'text-slate-700',
                                                                )}
                                                            >
                                                                {option.answer}
                                                            </span>
                                                        </button>
                                                    );
                                                },
                                            )}

                                            {activeState.answer_id !== null && (
                                                <div className="pt-1">
                                                    <button
                                                        type="button"
                                                        onClick={() =>
                                                            handleSelectOption(
                                                                null,
                                                            )
                                                        }
                                                        className="text-xs font-semibold text-slate-500 underline-offset-4 hover:text-rose-600 hover:underline"
                                                    >
                                                        Batalkan / Kosongkan Pilihan Jawaban
                                                    </button>
                                                </div>
                                            )}
                                        </div>
                                    )}
                                </div>

                                <div className="mt-8 flex flex-wrap items-center justify-between gap-3 border-t border-slate-100 pt-5">
                                    <Button
                                        type="button"
                                        variant="outline"
                                        disabled={currentIdx === 0}
                                        onClick={() =>
                                            setCurrentIdx((i) =>
                                                Math.max(0, i - 1),
                                            )
                                        }
                                        className="rounded-xl border-slate-200"
                                    >
                                        <ArrowLeft className="mr-2 size-4" />
                                        Soal Sebelumnya
                                    </Button>

                                    <button
                                        type="button"
                                        onClick={handleToggleFlag}
                                        className={cn(
                                            'inline-flex items-center gap-2 rounded-xl border px-4 py-2.5 text-xs font-bold transition-all sm:text-sm',
                                            activeState.is_flagged
                                                ? 'border-[#F59E0B] bg-[#FEF3C7] text-[#B45309]'
                                                : 'border-slate-200 bg-slate-50 text-slate-700 hover:bg-amber-50/60',
                                        )}
                                    >
                                        <Flag className="size-4" />
                                        {activeState.is_flagged
                                            ? 'Ditandai Ragu-ragu'
                                            : 'Ragu-ragu'}
                                    </button>

                                    {currentIdx + 1 < questions.length ? (
                                        <Button
                                            type="button"
                                            onClick={() =>
                                                setCurrentIdx((i) =>
                                                    Math.min(
                                                        questions.length - 1,
                                                        i + 1,
                                                    ),
                                                )
                                            }
                                            className="rounded-xl bg-[#2563EB] text-white hover:bg-[#1D4ED8]"
                                        >
                                            Soal Selanjutnya
                                            <ArrowRight className="ml-2 size-4" />
                                        </Button>
                                    ) : (
                                        <Button
                                            type="button"
                                            onClick={() =>
                                                setShowConfirmEndSubtest(true)
                                            }
                                            className="rounded-xl bg-emerald-600 text-white hover:bg-emerald-700"
                                        >
                                            <Send className="mr-2 size-4" />
                                            {next_subtest
                                                ? 'Selesaikan Subtes Ini'
                                                : 'Kumpulkan Seluruh Ujian'}
                                        </Button>
                                    )}
                                </div>
                            </div>
                        ) : (
                            <div className="rounded-2xl border border-slate-200 bg-white p-12 text-center">
                                <Layers className="mx-auto mb-3 size-10 text-[#2563EB]" />
                                <h3 className="text-lg font-bold text-slate-900">
                                    Belum Ada Soal pada Subtes Ini
                                </h3>
                                <p className="mt-1 text-sm text-slate-500">
                                    Silakan lanjut ke subtes berikutnya.
                                </p>
                                <Button
                                    type="button"
                                    onClick={handleTriggerEndSubtest}
                                    className="mt-4 rounded-xl bg-[#2563EB] text-white"
                                >
                                    Lanjut ke Subtes Berikutnya
                                </Button>
                            </div>
                        )}
                    </section>
                </main>

                {showConfirmEndSubtest && !isTransitionBreak && (
                    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/60 p-4 backdrop-blur-xs">
                        <div className="w-full max-w-md rounded-3xl border border-slate-200 bg-white p-6 shadow-2xl">
                            <div className="mx-auto mb-4 flex size-12 items-center justify-center rounded-2xl bg-blue-50 text-[#2563EB]">
                                <Lock className="size-6" />
                            </div>
                            <h3 className="text-center text-lg font-extrabold text-slate-900">
                                {next_subtest
                                    ? `Kunci Subtes ${active_subtest.short_label} & Lanjut?`
                                    : 'Kumpulkan Seluruh Ujian UTBK?'}
                            </h3>
                            <p className="mt-2 text-center text-xs leading-relaxed text-slate-600">
                                {next_subtest
                                    ? `Anda telah menjawab ${stats.answered} dari ${questions.length} soal pada subtes ${active_subtest.title}. Setelah dikunci, Anda tidak dapat kembali ke subtes ini.`
                                    : `Anda berada di subtes terakhir (${active_subtest.title}).Jawaban akan langsung dinilai dengan metode IRT skala 200–1000.`}
                            </p>
                            <div className="mt-6 flex items-center gap-3">
                                <Button
                                    type="button"
                                    variant="outline"
                                    onClick={() =>
                                        setShowConfirmEndSubtest(false)
                                    }
                                    className="flex-1 rounded-xl"
                                >
                                    Kembali Periksa
                                </Button>
                                <Button
                                    type="button"
                                    onClick={handleTriggerEndSubtest}
                                    className="flex-1 rounded-xl bg-[#2563EB] text-white hover:bg-[#1D4ED8]"
                                >
                                    {next_subtest
                                        ? 'Ya, Kunci & Lanjut'
                                        : 'Ya, Kumpulkan'}
                                </Button>
                            </div>
                        </div>
                    </div>
                )}

                {isTransitionBreak && next_subtest && (
                    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/75 p-4 backdrop-blur-sm">
                        <div className="w-full max-w-lg rounded-3xl border border-slate-200 bg-white p-8 text-center shadow-2xl">
                            <span className="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 px-3.5 py-1 text-xs font-bold text-emerald-700">
                                <CheckCircle2 className="size-4" />
                                Subtes {active_subtest.short_label} Selesai & Terkunci
                            </span>

                            <h2 className="mt-3 text-xl font-extrabold text-slate-900">
                                Jeda Transisi Antar-Subtes
                            </h2>
                            <p className="mt-1 text-xs text-slate-500">
                                Tarik napas sejenak. Subtes berikutnya akan dimulai secara otomatis dalam:
                            </p>

                            <div className="relative mx-auto my-6 flex size-32 items-center justify-center">
                                <svg
                                    className="size-32 -rotate-90 transform"
                                    viewBox="0 0 112 112"
                                >
                                    <circle
                                        cx="56"
                                        cy="56"
                                        r={circleRadius}
                                        stroke="#E2E8F0"
                                        strokeWidth="8"
                                        fill="transparent"
                                    />
                                    <circle
                                        cx="56"
                                        cy="56"
                                        r={circleRadius}
                                        stroke="#2563EB"
                                        strokeWidth="8"
                                        strokeDasharray={circleCircumference}
                                        strokeDashoffset={strokeDashoffset}
                                        strokeLinecap="round"
                                        fill="transparent"
                                        className="transition-all duration-1000 ease-linear"
                                    />
                                </svg>
                                <div className="absolute inset-0 flex flex-col items-center justify-center">
                                    <span className="font-mono text-3xl font-extrabold text-[#2563EB]">
                                        {transitionCountdown}
                                    </span>
                                    <span className="text-[10px] font-bold tracking-wider text-slate-400 uppercase">
                                        Detik
                                    </span>
                                </div>
                            </div>

                            <div className="rounded-2xl border border-blue-100 bg-[#EFF6FF]/70 p-4 text-left">
                                <span className="text-[10px] font-bold tracking-wider text-[#2563EB] uppercase">
                                    Subtes Berikutnya ({next_subtest.sequence_number}/
                                    {active_subtest.total_subtests})
                                </span>
                                <h3 className="mt-0.5 text-base font-extrabold text-slate-900">
                                    {next_subtest.title} ({next_subtest.short_label})
                                </h3>
                                <p className="mt-1 text-xs text-slate-600">
                                    {next_subtest.category} •{' '}
                                    <strong>
                                        {next_subtest.question_count} Soal
                                    </strong>{' '}
                                    • Durasi{' '}
                                    <strong>
                                        {next_subtest.duration_minutes} Menit
                                    </strong>
                                </p>
                            </div>

                            <Button
                                type="button"
                                disabled={isSubmittingTransition}
                                onClick={advanceToNextSubtestOrFinish}
                                className="mt-6 h-12 w-full rounded-xl bg-[#2563EB] text-sm font-bold text-white hover:bg-[#1D4ED8]"
                            >
                                <SkipForward className="mr-2 size-4" />
                                {isSubmittingTransition
                                    ? 'Memuat Subtes Berikutnya...'
                                    : 'Mulai Subtes Berikutnya Sekarang →'}
                            </Button>
                        </div>
                    </div>
                )}

                {showCheatWarning && (
                    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/70 p-4 backdrop-blur-xs">
                        <div className="w-full max-w-md rounded-3xl border border-rose-200 bg-white p-6 text-center shadow-2xl">
                            <div className="mx-auto mb-3 flex size-12 items-center justify-center rounded-2xl bg-rose-50 text-rose-600">
                                <ShieldAlert className="size-6" />
                            </div>
                            <h3 className="text-lg font-extrabold text-slate-900">
                                Peringatan Pengawas Sistem ({cheatStrikes}/2)
                            </h3>
                            <p className="mt-2 text-xs leading-relaxed text-slate-600">
                                Sistem mendeteksi Anda berpindah tab atau meninggalkan jendela ujian. Apabila terdeteksi sekali lagi, sesi ujian akan dikumpulkan secara otomatis.
                            </p>
                            <Button
                                type="button"
                                onClick={() => setShowCheatWarning(false)}
                                className="mt-5 w-full rounded-xl bg-rose-600 text-white hover:bg-rose-700"
                            >
                                <AlertTriangle className="mr-2 size-4" />
                                Saya Mengerti
                            </Button>
                        </div>
                    </div>
                )}
            </div>
        </>
    );
}
