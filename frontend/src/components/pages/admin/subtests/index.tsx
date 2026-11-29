'use client';

import Link from 'next/link';
import { useForm } from '@/hooks/use-form';
import {
    ArrowLeft,
    Clock,
    FileQuestion,
    Layers,
    Save,
    Settings2,
} from 'lucide-react';
import type { FormEvent } from 'react';
import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { adminQuestionsIndex, adminTryoutsIndex } from '@/routes';
import { api } from '@/lib/api/endpoints';

interface SubtestAdminItem {
    id: number;
    subtest_type: string;
    short_label: string;
    category: string;
    title: string;
    duration_minutes: number;
    question_count: number;
    actual_questions_count: number;
    order_index: number;
}

interface AdminSubtestsProps {
    tryout: {
        id: number;
        code: string;
        title: string;
        is_active: boolean;
    };
    subtests: SubtestAdminItem[];
}

function SubtestConfigCard({
    tryoutId,
    subtest,
}: {
    tryoutId: number;
    subtest: SubtestAdminItem;
}) {
    const [editing, setEditing] = useState(false);
    const { data, setData, put, processing } = useForm({
        title: subtest.title,
        duration_minutes: subtest.duration_minutes,
        question_count: subtest.question_count,
    });

    const handleSave = (e: FormEvent) => {
        e.preventDefault();
        put(
            api.admin.subtest(tryoutId, subtest.id),
            {
                onSuccess: () => setEditing(false),
            },
        );
    };

    return (
        <div className="flex flex-col justify-between rounded-2xl border border-slate-200 bg-white p-5 shadow-xs dark:border-neutral-800 dark:bg-neutral-900">
            <div className="space-y-3">
                <div className="flex items-center justify-between">
                    <div className="flex items-center gap-2">
                        <span className="rounded-lg bg-blue-50 px-2.5 py-1 font-mono text-xs font-extrabold text-[#2563EB]">
                            #{subtest.order_index} • {subtest.short_label}
                        </span>
                        <span className="text-xs font-medium text-slate-500">
                            {subtest.category}
                        </span>
                    </div>
                    <button
                        type="button"
                        onClick={() => setEditing((v) => !v)}
                        className="inline-flex items-center gap-1 text-xs font-semibold text-slate-500 hover:text-[#2563EB]"
                    >
                        <Settings2 className="size-3.5" />
                        {editing ? 'Tutup' : 'Atur Durasi'}
                    </button>
                </div>

                <h2 className="text-base font-bold text-slate-900 dark:text-white">
                    {subtest.title}
                </h2>

                {editing ? (
                    <form
                        onSubmit={handleSave}
                        className="space-y-3 rounded-xl border border-blue-100 bg-blue-50/40 p-3.5"
                    >
                        <div className="grid grid-cols-2 gap-3">
                            <div>
                                <label className="block text-[11px] font-bold text-slate-600 uppercase">
                                    Durasi (Menit)
                                </label>
                                <input
                                    type="number"
                                    step="0.5"
                                    min="1"
                                    max="180"
                                    value={data.duration_minutes}
                                    onChange={(e) =>
                                        setData(
                                            'duration_minutes',
                                            Number(e.target.value),
                                        )
                                    }
                                    className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 font-mono text-xs font-bold"
                                />
                            </div>
                            <div>
                                <label className="block text-[11px] font-bold text-slate-600 uppercase">
                                    Target Soal
                                </label>
                                <input
                                    type="number"
                                    min="1"
                                    max="100"
                                    value={data.question_count}
                                    onChange={(e) =>
                                        setData(
                                            'question_count',
                                            Number(e.target.value),
                                        )
                                    }
                                    className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 font-mono text-xs font-bold"
                                />
                            </div>
                        </div>
                        <Button
                            type="submit"
                            size="sm"
                            disabled={processing}
                            className="h-8 w-full rounded-lg bg-[#2563EB] text-xs text-white"
                        >
                            <Save className="mr-1.5 size-3.5" />
                            Simpan Konfigurasi Subtes
                        </Button>
                    </form>
                ) : (
                    <div className="grid grid-cols-2 gap-2 rounded-xl bg-slate-50 p-3 text-xs dark:bg-neutral-800/60">
                        <div className="flex items-center gap-2">
                            <Clock className="size-4 text-[#2563EB]" />
                            <div>
                                <span className="block text-[10px] text-slate-500">
                                    Alokasi Waktu
                                </span>
                                <span className="font-mono font-bold text-slate-900 dark:text-white">
                                    {subtest.duration_minutes} Menit
                                </span>
                            </div>
                        </div>
                        <div className="flex items-center gap-2">
                            <FileQuestion className="size-4 text-[#2563EB]" />
                            <div>
                                <span className="block text-[10px] text-slate-500">
                                    Bank Soal
                                </span>
                                <span className="font-mono font-bold text-slate-900 dark:text-white">
                                    {subtest.actual_questions_count} /{' '}
                                    {subtest.question_count} Soal
                                </span>
                            </div>
                        </div>
                    </div>
                )}
            </div>

            <div className="mt-4 border-t border-slate-100 pt-4 dark:border-neutral-800">
                <Button
                    asChild
                    className="w-full rounded-xl bg-[#2563EB] text-xs font-bold text-white hover:bg-[#1D4ED8]"
                >
                    <Link
                        href={adminQuestionsIndex(tryoutId, subtest.id)}
                    >
                        <FileQuestion className="mr-2 size-4" />
                        Kelola Soal & Pembahasan ({subtest.actual_questions_count})
                    </Link>
                </Button>
            </div>
        </div>
    );
}

export default function AdminSubtestsPage({
    tryout,
    subtests = [],
}: AdminSubtestsProps) {
    return (
        <>
            <title>{`7 Subtes • ${tryout.title} • Admin | L2 Academy`}</title>
            <div className="flex flex-1 flex-col gap-6 bg-[#F8FAFC] p-4 md:p-6 dark:bg-neutral-950">
                <div className="flex items-center justify-between">
                    <Button
                        asChild
                        variant="ghost"
                        size="sm"
                        className="rounded-xl text-slate-600"
                    >
                        <Link href={adminTryoutsIndex()}>
                            <ArrowLeft className="mr-2 size-4" />
                            Kembali ke Daftar Paket Try Out
                        </Link>
                    </Button>
                    <span className="rounded-lg bg-blue-50 px-3 py-1 font-mono text-xs font-bold text-[#2563EB]">
                        {tryout.code}
                    </span>
                </div>

                <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs dark:border-neutral-800 dark:bg-neutral-900">
                    <div className="flex items-center gap-2 text-xs font-bold text-[#2563EB]">
                        <Layers className="size-4" />
                        Konfigurasi 7 Subtes UTBK-SNBT
                    </div>
                    <h1 className="mt-1 text-2xl font-extrabold text-slate-900 dark:text-white">
                        {tryout.title}
                    </h1>
                    <p className="mt-1 text-sm text-slate-600 dark:text-slate-400">
                        Pilih salah satu dari 7 subtes di bawah ini untuk menambahkan atau mengubah butir soal, opsi jawaban A–E, dan pembahasan.
                    </p>
                </div>

                <div className="grid gap-5 md:grid-cols-2 lg:grid-cols-3">
                    {subtests.map((sub) => (
                        <SubtestConfigCard
                            key={sub.id}
                            tryoutId={tryout.id}
                            subtest={sub}
                        />
                    ))}
                </div>
            </div>
        </>
    );
}
