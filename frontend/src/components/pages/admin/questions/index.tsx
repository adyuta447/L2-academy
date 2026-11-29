'use client';

import Link from 'next/link';
import { useForm } from '@/hooks/use-form';
import {
    ArrowLeft,
    CheckCircle2,
    Edit,
    FileQuestion,
    Plus,
    Save,
    Sparkles,
    Trash2,
    X,
} from 'lucide-react';
import type { FormEvent } from 'react';
import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';
import { adminSubtestsIndex } from '@/routes';
import { useVisit } from '@/hooks/use-visit';
import { api } from '@/lib/api/endpoints';

interface QuestionAnswerItem {
    id?: number;
    label: string;
    answer: string;
    is_correct: boolean;
}

interface AdminQuestionRecord {
    id: number;
    number: number;
    stimulus: string | null;
    question: string;
    type: 'multiple-choice' | 'complex-multiple-choice' | 'short-answer';
    difficulty: 'easy' | 'medium' | 'hard';
    empirical_difficulty_p: number;
    irt_weight: number;
    correct_answer_id: number | null;
    correct_text_answer: string | null;
    explain: string | null;
    answers: QuestionAnswerItem[];
}

interface AdminQuestionsProps {
    tryout: {
        id: number;
        code: string;
        title: string;
    };
    subtest: {
        id: number;
        subtest_type: string;
        short_label: string;
        category: string;
        title: string;
        duration_minutes: number;
        question_count: number;
        order_index: number;
    };
    questions: AdminQuestionRecord[];
}

const defaultOptions = (): QuestionAnswerItem[] => [
    { label: 'A', answer: '', is_correct: true },
    { label: 'B', answer: '', is_correct: false },
    { label: 'C', answer: '', is_correct: false },
    { label: 'D', answer: '', is_correct: false },
    { label: 'E', answer: '', is_correct: false },
];

export default function AdminQuestionsPage({
    tryout,
    subtest,
    questions = [],
}: AdminQuestionsProps) {
    const [editingId, setEditingId] = useState<number | null>(null);
    const [showForm, setShowForm] = useState<boolean>(questions.length === 0);

    const { data, setData, post, put, processing, errors, reset } = useForm<{
        stimulus: string;
        question: string;
        type: 'multiple-choice' | 'complex-multiple-choice' | 'short-answer';
        difficulty: 'easy' | 'medium' | 'hard';
        explain: string;
        correct_text_answer: string;
        answers: QuestionAnswerItem[];
    }>({
        stimulus: '',
        question: '',
        type: 'multiple-choice',
        difficulty: 'medium',
        explain: '',
        correct_text_answer: '',
        answers: defaultOptions(),
    });

    const openCreateForm = () => {
        setEditingId(null);
        reset();
        setData({
            stimulus: '',
            question: '',
            type: 'multiple-choice',
            difficulty: 'medium',
            explain: '',
            correct_text_answer: '',
            answers: defaultOptions(),
        });
        setShowForm(true);
    };

    const openEditForm = (q: AdminQuestionRecord) => {
        setEditingId(q.id);
        setData({
            stimulus: q.stimulus ?? '',
            question: q.question,
            type: q.type,
            difficulty: q.difficulty,
            explain: q.explain ?? '',
            correct_text_answer: q.correct_text_answer ?? '',
            answers:
                q.answers.length > 0
                    ? q.answers.map((a) => ({
                          id: a.id,
                          label: a.label,
                          answer: a.answer,
                          is_correct: a.is_correct,
                      }))
                    : defaultOptions(),
        });
        setShowForm(true);
    };

    const handleSelectCorrectOption = (idx: number) => {
        setData(
            'answers',
            data.answers.map((opt, i) => ({
                ...opt,
                is_correct: i === idx,
            })),
        );
    };

    const handleOptionTextChange = (idx: number, value: string) => {
        setData(
            'answers',
            data.answers.map((opt, i) =>
                i === idx ? { ...opt, answer: value } : opt,
            ),
        );
    };

    const visit = useVisit();

    const handleSubmit = (e: FormEvent) => {
        e.preventDefault();

        if (editingId !== null) {
            put(
                api.admin.question(tryout.id, subtest.id, editingId),
                {
                    onSuccess: () => {
                        setShowForm(false);
                        setEditingId(null);
                    },
                },
            );
        } else {
            post(
                api.admin.questions(tryout.id, subtest.id),
                {
                    onSuccess: () => {
                        reset();
                        setShowForm(false);
                    },
                },
            );
        }
    };

    const handleDelete = (q: AdminQuestionRecord) => {
        if (window.confirm(`Hapus Soal #${q.number} dari subtes ini?`)) {
            void visit('delete', api.admin.question(tryout.id, subtest.id, q.id));
        }
    };

    return (
        <>
            <title>{`Bank Soal ${subtest.short_label} • ${tryout.title} • Admin | L2 Academy`}</title>
            <div className="flex flex-1 flex-col gap-6 bg-[#F8FAFC] p-4 md:p-6 dark:bg-neutral-950">
                <div className="flex items-center justify-between">
                    <Button
                        asChild
                        variant="ghost"
                        size="sm"
                        className="rounded-xl text-slate-600"
                    >
                        <Link href={adminSubtestsIndex(tryout.id)}>
                            <ArrowLeft className="mr-2 size-4" />
                            Kembali ke 7 Subtes ({tryout.code})
                        </Link>
                    </Button>
                    <Button
                        type="button"
                        onClick={openCreateForm}
                        className="rounded-xl bg-[#2563EB] text-white hover:bg-[#1D4ED8]"
                    >
                        <Plus className="mr-2 size-4" />
                        Tambah Soal & Pembahasan
                    </Button>
                </div>

                <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs dark:border-neutral-800 dark:bg-neutral-900">
                    <div className="flex flex-wrap items-center justify-between gap-4">
                        <div>
                            <div className="flex items-center gap-2">
                                <span className="rounded-lg bg-blue-50 px-2.5 py-1 font-mono text-xs font-extrabold text-[#2563EB]">
                                    Subtes #{subtest.order_index} •{' '}
                                    {subtest.short_label}
                                </span>
                                <span className="text-xs font-semibold text-slate-500">
                                    {subtest.category}
                                </span>
                            </div>
                            <h1 className="mt-1.5 text-2xl font-extrabold text-slate-900 dark:text-white">
                                {subtest.title}
                            </h1>
                            <p className="text-xs text-slate-500">
                                Paket: {tryout.title} • Durasi{' '}
                                {subtest.duration_minutes} Menit • Terinput{' '}
                                {questions.length} dari target{' '}
                                {subtest.question_count} soal
                            </p>
                        </div>
                    </div>
                </div>

                {showForm && (
                    <form
                        onSubmit={handleSubmit}
                        className="space-y-5 rounded-2xl border-2 border-[#2563EB] bg-white p-6 shadow-md dark:bg-neutral-900"
                    >
                        <div className="flex items-center justify-between border-b border-slate-100 pb-4">
                            <h2 className="text-lg font-extrabold text-slate-900 dark:text-white">
                                {editingId !== null
                                    ? 'Edit Butir Soal & Pembahasan'
                                    : 'Tambah Butir Soal UTBK Baru'}
                            </h2>
                            <button
                                type="button"
                                onClick={() => setShowForm(false)}
                                className="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700"
                            >
                                <X className="size-5" />
                            </button>
                        </div>

                        <div className="grid gap-4 sm:grid-cols-2">
                            <div>
                                <label className="mb-1 block text-xs font-bold text-slate-700 uppercase">
                                    Tipe Soal
                                </label>
                                <select
                                    value={data.type}
                                    onChange={(e) =>
                                        setData(
                                            'type',
                                            e.target.value as
                                                | 'multiple-choice'
                                                | 'complex-multiple-choice'
                                                | 'short-answer',
                                        )
                                    }
                                    className="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm font-medium"
                                >
                                    <option value="multiple-choice">
                                        Pilihan Ganda (Opsi A–E)
                                    </option>
                                    <option value="short-answer">
                                        Isian Singkat
                                    </option>
                                </select>
                            </div>

                            <div>
                                <label className="mb-1 block text-xs font-bold text-slate-700 uppercase">
                                    Tingkat Kesulitan Awal (Prior IRT)
                                </label>
                                <select
                                    value={data.difficulty}
                                    onChange={(e) =>
                                        setData(
                                            'difficulty',
                                            e.target.value as
                                                | 'easy'
                                                | 'medium'
                                                | 'hard',
                                        )
                                    }
                                    className="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm font-medium"
                                >
                                    <option value="easy">
                                        Mudah (Prior p = 0.75)
                                    </option>
                                    <option value="medium">
                                        Sedang (Prior p = 0.50)
                                    </option>
                                    <option value="hard">
                                        HOTS / Sulit (Prior p = 0.25 • Bobot Tinggi)
                                    </option>
                                </select>
                            </div>
                        </div>

                        <div>
                            <label className="mb-1 block text-xs font-bold text-slate-700 uppercase">
                                Pertanyaan *
                            </label>
                            <textarea
                                rows={4}
                                value={data.question}
                                onChange={(e) =>
                                    setData('question', e.target.value)
                                }
                                placeholder="Masukkan pertanyaan..."
                                className="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm"
                                required
                            />
                            {errors.question && (
                                <p className="mt-1 text-xs text-rose-600">
                                    {errors.question}
                                </p>
                            )}
                        </div>

                        {data.type === 'short-answer' ? (
                            <div>
                                <label className="mb-1 block text-xs font-bold text-slate-700 uppercase">
                                    Kunci Jawaban Isian Singkat *
                                </label>
                                <input
                                    type="text"
                                    value={data.correct_text_answer}
                                    onChange={(e) =>
                                        setData(
                                            'correct_text_answer',
                                            e.target.value,
                                        )
                                    }
                                    className="w-full max-w-md rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm font-bold"
                                    required
                                />
                            </div>
                        ) : (
                            <div className="space-y-2.5">
                                <label className="block text-xs font-bold text-slate-700 uppercase">
                                    Opsi Jawaban A–E (Pilih Satu Kunci Jawaban Benar) *
                                </label>
                                {data.answers.map((opt, idx) => (
                                    <div
                                        key={opt.label}
                                        className={cn(
                                            'flex items-center gap-3 rounded-xl border p-3',
                                            opt.is_correct
                                                ? 'border-emerald-500 bg-emerald-50/50'
                                                : 'border-slate-200 bg-slate-50/50',
                                        )}
                                    >
                                        <button
                                            type="button"
                                            onClick={() =>
                                                handleSelectCorrectOption(idx)
                                            }
                                            className={cn(
                                                'flex size-8 shrink-0 items-center justify-center rounded-lg font-mono text-xs font-extrabold',
                                                opt.is_correct
                                                    ? 'bg-emerald-600 text-white'
                                                    : 'bg-white text-slate-700 ring-1 ring-slate-300',
                                            )}
                                            title="Klik untuk jadikan Kunci Jawaban"
                                        >
                                            {opt.label}
                                        </button>
                                        <input
                                            type="text"
                                            value={opt.answer}
                                            onChange={(e) =>
                                                handleOptionTextChange(
                                                    idx,
                                                    e.target.value,
                                                )
                                            }
                                            placeholder={`Teks opsi ${opt.label}...`}
                                            className="flex-1 rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                            required
                                        />
                                        <button
                                            type="button"
                                            onClick={() =>
                                                handleSelectCorrectOption(idx)
                                            }
                                            className={cn(
                                                'rounded-lg px-2.5 py-1 text-xs font-bold',
                                                opt.is_correct
                                                    ? 'bg-emerald-600 text-white'
                                                    : 'text-slate-500 hover:bg-slate-200',
                                            )}
                                        >
                                            {opt.is_correct
                                                ? '✓ Kunci'
                                                : 'Set Kunci'}
                                        </button>
                                    </div>
                                ))}
                            </div>
                        )}

                        <div>
                            <label className="mb-1 block text-xs font-bold text-[#2563EB] uppercase">
                                Pembahasan Lengkap (Ditampilkan ke Siswa Setelah Ujian) *
                            </label>
                            <textarea
                                rows={4}
                                value={data.explain}
                                onChange={(e) =>
                                    setData('explain', e.target.value)
                                }
                                placeholder="Tuliskan langkah penyelesaian, rumus cepat, atau analisis silogisme..."
                                className="w-full rounded-xl border border-blue-200 bg-blue-50/20 px-3.5 py-2.5 text-sm"
                            />
                        </div>

                        <div className="flex justify-end gap-3 pt-2">
                            <Button
                                type="button"
                                variant="outline"
                                onClick={() => setShowForm(false)}
                                className="rounded-xl"
                            >
                                Batal
                            </Button>
                            <Button
                                type="submit"
                                disabled={processing}
                                className="rounded-xl bg-[#2563EB] text-white hover:bg-[#1D4ED8]"
                            >
                                <Save className="mr-2 size-4" />
                                {processing
                                    ? 'Menyimpan...'
                                    : editingId !== null
                                      ? 'Simpan Perubahan Soal'
                                      : 'Simpan Soal Baru'}
                            </Button>
                        </div>
                    </form>
                )}

                <div className="space-y-4">
                    {questions.length === 0 ? (
                        <div className="rounded-2xl border border-slate-200 bg-white p-12 text-center">
                            <FileQuestion className="mx-auto mb-3 size-10 text-slate-400" />
                            <h3 className="text-base font-bold text-slate-900">
                                Belum Ada Soal pada Subtes Ini
                            </h3>
                            <p className="mt-1 text-xs text-slate-500">
                                Klik tombol &ldquo;Tambah Soal & Pembahasan&rdquo; untuk mulai mengisi bank soal.
                            </p>
                        </div>
                    ) : (
                        questions.map((q) => (
                            <div
                                key={q.id}
                                className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs dark:border-neutral-800 dark:bg-neutral-900"
                            >
                                <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-3.5">
                                    <div className="flex items-center gap-2">
                                        <span className="rounded-lg bg-[#2563EB] px-2.5 py-1 font-mono text-xs font-extrabold text-white">
                                            Soal #{q.number}
                                        </span>
                                        <span className="rounded-md bg-slate-100 px-2.5 py-1 text-xs font-semibold text-slate-700">
                                            Kesulitan: {q.difficulty.toUpperCase()} • Bobot IRT:{' '}
                                            {q.irt_weight.toFixed(2)}
                                        </span>
                                    </div>
                                    <div className="flex items-center gap-2">
                                        <Button
                                            type="button"
                                            size="sm"
                                            variant="outline"
                                            onClick={() => openEditForm(q)}
                                            className="h-8 rounded-lg text-xs"
                                        >
                                            <Edit className="mr-1.5 size-3.5" />
                                            Edit Soal & Pembahasan
                                        </Button>
                                        <Button
                                            type="button"
                                            size="sm"
                                            variant="outline"
                                            onClick={() => handleDelete(q)}
                                            className="h-8 rounded-lg border-rose-200 text-xs text-rose-600 hover:bg-rose-50"
                                        >
                                            <Trash2 className="size-3.5" />
                                        </Button>
                                    </div>
                                </div>

                                <div className="mt-4 space-y-2">
                                    {q.stimulus && (
                                        <p className="text-xs leading-relaxed whitespace-pre-line text-slate-600 dark:text-slate-300">
                                            {q.stimulus}
                                        </p>
                                    )}
                                    <p className="text-sm font-semibold text-slate-900 dark:text-white">
                                        {q.question}
                                    </p>
                                </div>

                                <div className="mt-3 grid gap-2 sm:grid-cols-2">
                                    {q.answers.map((a) => (
                                        <div
                                            key={a.id ?? a.label}
                                            className={cn(
                                                'flex items-start gap-2.5 rounded-xl border p-3 text-xs',
                                                a.is_correct
                                                    ? 'border-emerald-500 bg-emerald-50/70 font-semibold text-emerald-900'
                                                    : 'border-slate-200 bg-slate-50/50 text-slate-700',
                                            )}
                                        >
                                            <span
                                                className={cn(
                                                    'flex size-6 shrink-0 items-center justify-center rounded font-mono font-bold',
                                                    a.is_correct
                                                        ? 'bg-emerald-600 text-white'
                                                        : 'bg-slate-200 text-slate-700',
                                                )}
                                            >
                                                {a.label}
                                            </span>
                                            <span className="flex-1 pt-0.5">
                                                {a.answer}
                                            </span>
                                            {a.is_correct && (
                                                <CheckCircle2 className="size-4 shrink-0 text-emerald-600" />
                                            )}
                                        </div>
                                    ))}
                                </div>

                                {q.explain && (
                                    <div className="mt-4 rounded-xl border border-blue-100 bg-[#EFF6FF]/60 p-4 text-xs leading-relaxed text-slate-800">
                                        <span className="mb-1 flex items-center gap-1.5 font-extrabold text-[#2563EB] uppercase">
                                            <Sparkles className="size-3.5" />
                                            Pembahasan:
                                        </span>
                                        {q.explain}
                                    </div>
                                )}
                            </div>
                        ))
                    )}
                </div>
            </div>
        </>
    );
}
