'use client';

import Link from 'next/link';
import { useForm } from '@/hooks/use-form';
import {
    AlertTriangle,
    ArrowLeft,
    CheckCircle2,
    Clock,
    FileQuestion,
    Layers,
    ListOrdered,
    Lock,
    Play,
    Shuffle,
    Sparkles,
} from 'lucide-react';
import type { FormEvent } from 'react';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';
import { tryoutExam, tryoutIndex, tryoutResult } from '@/routes';
import { api } from '@/lib/api/endpoints';

interface SubtestBlueprint {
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

interface TryoutShowProps {
    tryout: {
        id: number;
        code: string;
        title: string;
        description: string | null;
        start_at: string | null;
        end_at: string | null;
        is_closed: boolean;
        is_upcoming: boolean;
        duration_minutes: number;
        questions_count: number;
        actual_questions_count: number;
        subtests_count: number;
    };
    subtests: SubtestBlueprint[];
    existing_session: {
        token: string;
        status: string;
        subtest_order_mode: 'sequential' | 'random';
        current_subtest_index: number;
        total_score: number | null;
    } | null;
}

export default function TryoutShow({
    tryout,
    subtests = [],
    existing_session,
}: TryoutShowProps) {
    const { data, setData, post, processing } = useForm<{
        subtest_order_mode: 'sequential' | 'random';
    }>({
        subtest_order_mode:
            existing_session?.subtest_order_mode ?? 'sequential',
    });

    const handleStart = (e: FormEvent) => {
        e.preventDefault();
        post(api.tryouts.start(tryout.code));
    };

    const isCompleted =
        existing_session?.status === 'completed' ||
        existing_session?.status === 'expired';
    const isInProgress =
        existing_session?.status === 'in_progress' ||
        existing_session?.status === 'subtest_break';

    return (
        <>
            <title>{`Persiapan ${tryout.title} | L2 Academy`}</title>
            <div className="flex flex-1 flex-col gap-6 bg-[#F8FAFC] p-4 md:p-6 dark:bg-neutral-950">
                <div className="flex items-center justify-between">
                    <Button
                        asChild
                        variant="ghost"
                        size="sm"
                        className="rounded-xl text-slate-600"
                    >
                        <Link href={tryoutIndex()}>
                            <ArrowLeft className="mr-2 size-4" />
                            Kembali ke Katalog Paket
                        </Link>
                    </Button>
                    <span className="rounded-lg bg-blue-50 px-3 py-1 font-mono text-xs font-bold text-[#2563EB]">
                        Kode Paket: {tryout.code}
                    </span>
                </div>

                <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs dark:border-neutral-800 dark:bg-neutral-900">
                    <div className="flex flex-col justify-between gap-6 lg:flex-row lg:items-center">
                        <div className="space-y-2">
                            <div className="inline-flex items-center gap-2 rounded-full bg-blue-50 px-3 py-1 text-xs font-semibold text-[#2563EB]">
                                <Sparkles className="size-3.5" />
                                Simulasi UTBK-SNBT • Penilaian IRT (200–1000)
                            </div>
                            <h1 className="text-2xl font-extrabold text-slate-900 dark:text-white">
                                {tryout.title}
                            </h1>
                            {tryout.description && (
                                <p className="max-w-3xl text-sm text-slate-600 dark:text-slate-400">
                                    {tryout.description}
                                </p>
                            )}
                        </div>

                        <div className="grid shrink-0 grid-cols-3 gap-3 rounded-2xl border border-slate-100 bg-slate-50 p-4 text-center dark:border-neutral-800 dark:bg-neutral-800/60">
                            <div className="px-2">
                                <Layers className="mx-auto mb-1 size-4 text-[#2563EB]" />
                                <span className="block text-base font-extrabold text-slate-900 dark:text-white">
                                    {tryout.subtests_count}
                                </span>
                                <span className="text-[11px] text-slate-500">
                                    Subtes
                                </span>
                            </div>
                            <div className="border-x border-slate-200 px-3 dark:border-neutral-700">
                                <Clock className="mx-auto mb-1 size-4 text-[#2563EB]" />
                                <span className="block text-base font-extrabold text-slate-900 dark:text-white">
                                    {tryout.duration_minutes}m
                                </span>
                                <span className="text-[11px] text-slate-500">
                                    Total Waktu
                                </span>
                            </div>
                            <div className="px-2">
                                <FileQuestion className="mx-auto mb-1 size-4 text-[#2563EB]" />
                                <span className="block text-base font-extrabold text-slate-900 dark:text-white">
                                    {tryout.actual_questions_count > 0
                                        ? tryout.actual_questions_count
                                        : tryout.questions_count}
                                </span>
                                <span className="text-[11px] text-slate-500">
                                    Total Soal
                                </span>
                            </div>
                        </div>
                    </div>
                </div>

                <div className="grid gap-6 lg:grid-cols-3">
                    <div className="space-y-6 lg:col-span-2">
                        <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs dark:border-neutral-800 dark:bg-neutral-900">
                            <div className="mb-4">
                                <h2 className="text-lg font-bold text-slate-900 dark:text-white">
                                    Rincian 7 Subtes Standar SNPMB
                                </h2>
                                <p className="text-xs text-slate-500">
                                    Setiap subtes memiliki alokasi waktu tersendiri. Terdapat jeda transisi 10 detik setiap pergantian subtes.
                                </p>
                            </div>

                            <div className="overflow-x-auto">
                                <table className="w-full text-left text-sm">
                                    <thead>
                                        <tr className="border-b border-slate-100 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-neutral-800">
                                            <th className="pb-3 pr-3">#</th>
                                            <th className="pb-3 pr-4">Subtes</th>
                                            <th className="pb-3 pr-4">Kategori</th>
                                            <th className="pb-3 pr-4 text-center">
                                                Target Soal
                                            </th>
                                            <th className="pb-3 text-right">
                                                Alokasi Waktu
                                            </th>
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-slate-100 dark:divide-neutral-800">
                                        {subtests.map((sub, idx) => (
                                            <tr key={sub.id}>
                                                <td className="py-3.5 pr-3 font-mono text-xs font-bold text-slate-400">
                                                    0{idx + 1}
                                                </td>
                                                <td className="py-3.5 pr-4">
                                                    <div className="flex items-center gap-2.5">
                                                        <span className="inline-flex w-11 justify-center rounded-md bg-blue-50 px-2 py-0.5 font-mono text-xs font-bold text-[#2563EB]">
                                                            {sub.short_label}
                                                        </span>
                                                        <span className="font-semibold text-slate-900 dark:text-white">
                                                            {sub.title}
                                                        </span>
                                                    </div>
                                                </td>
                                                <td className="py-3.5 pr-4 text-xs text-slate-500">
                                                    {sub.category}
                                                </td>
                                                <td className="py-3.5 pr-4 text-center text-xs font-semibold text-slate-700 dark:text-slate-300">
                                                    {sub.actual_questions_count > 0
                                                        ? `${sub.actual_questions_count} Soal`
                                                        : `${sub.question_count} Soal`}
                                                </td>
                                                <td className="py-3.5 text-right font-mono text-xs font-bold text-slate-900 dark:text-white">
                                                    {sub.duration_minutes} menit
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        </div>

                        <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs dark:border-neutral-800 dark:bg-neutral-900">
                            <h3 className="text-base font-bold text-slate-900 dark:text-white">
                                Peraturan Ujian & Sistem Penilaian IRT
                            </h3>
                            <ul className="mt-3 space-y-2.5 text-xs leading-relaxed text-slate-600 dark:text-slate-400">
                                <li className="flex items-start gap-2.5">
                                    <Lock className="mt-0.5 size-4 shrink-0 text-[#2563EB]" />
                                    <span>
                                        <strong>Penguncian Subtes Ketat:</strong> Anda hanya dapat mengerjakan soal pada subtes yang sedang aktif. Setelah waktu subtes habis atau Anda melanjutkan ke subtes berikutnya, subtes sebelumnya terkunci permanen.
                                    </span>
                                </li>
                                <li className="flex items-start gap-2.5">
                                    <CheckCircle2 className="mt-0.5 size-4 shrink-0 text-emerald-600" />
                                    <span>
                                        <strong>Tanpa Nilai Minus (Skor IRT 200–1000):</strong> Jawaban salah maupun kosong bernilai 0 poin mentah (tidak mengurangi skor). Soal yang lebih sulit secara statistik memiliki bobot IRT lebih tinggi.
                                    </span>
                                </li>
                                <li className="flex items-start gap-2.5">
                                    <AlertTriangle className="mt-0.5 size-4 shrink-0 text-amber-600" />
                                    <span>
                                        <strong>Sistem Anti-Curang:</strong> Berpindah tab browser atau keluar dari jendela ujian akan tercatat oleh pengawas sistem otomatis.
                                    </span>
                                </li>
                            </ul>
                        </div>
                    </div>

                    <div className="space-y-6">
                        <form
                            onSubmit={handleStart}
                            className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs dark:border-neutral-800 dark:bg-neutral-900"
                        >
                            <h2 className="text-lg font-bold text-slate-900 dark:text-white">
                                Pilih Mode Urutan Subtes
                            </h2>
                            <p className="mt-1 text-xs text-slate-500">
                                Sesuaikan simulasi dengan strategi pengerjaan yang ingin Anda latih.
                            </p>

                            <div className="mt-4 space-y-3">
                                <button
                                    type="button"
                                    disabled={isInProgress || isCompleted}
                                    onClick={() =>
                                        setData(
                                            'subtest_order_mode',
                                            'sequential',
                                        )
                                    }
                                    className={cn(
                                        'flex w-full items-start gap-3.5 rounded-2xl border p-4 text-left transition-all',
                                        data.subtest_order_mode === 'sequential'
                                            ? 'border-[#2563EB] bg-blue-50/60 ring-2 ring-[#2563EB]/20 dark:bg-blue-950/30'
                                            : 'border-slate-200 hover:border-slate-300 dark:border-neutral-800',
                                    )}
                                >
                                    <div
                                        className={cn(
                                            'flex size-10 shrink-0 items-center justify-center rounded-xl',
                                            data.subtest_order_mode ===
                                                'sequential'
                                                ? 'bg-[#2563EB] text-white'
                                                : 'bg-slate-100 text-slate-600 dark:bg-neutral-800',
                                        )}
                                    >
                                        <ListOrdered className="size-5" />
                                    </div>
                                    <div className="space-y-1">
                                        <div className="flex items-center gap-2">
                                            <span className="text-sm font-bold text-slate-900 dark:text-white">
                                                Berurutan (Standar Resmi)
                                            </span>
                                        </div>
                                        <p className="text-xs leading-relaxed text-slate-600 dark:text-slate-400">
                                            Subtes disajikan sesuai urutan resmi SNPMB mulai dari PU, PPU, PBM, PK, LBI, LBE, hingga PM.
                                        </p>
                                    </div>
                                </button>

                                <button
                                    type="button"
                                    disabled={isInProgress || isCompleted}
                                    onClick={() =>
                                        setData('subtest_order_mode', 'random')
                                    }
                                    className={cn(
                                        'flex w-full items-start gap-3.5 rounded-2xl border p-4 text-left transition-all',
                                        data.subtest_order_mode === 'random'
                                            ? 'border-[#2563EB] bg-blue-50/60 ring-2 ring-[#2563EB]/20 dark:bg-blue-950/30'
                                            : 'border-slate-200 hover:border-slate-300 dark:border-neutral-800',
                                    )}
                                >
                                    <div
                                        className={cn(
                                            'flex size-10 shrink-0 items-center justify-center rounded-xl',
                                            data.subtest_order_mode === 'random'
                                                ? 'bg-[#2563EB] text-white'
                                                : 'bg-slate-100 text-slate-600 dark:bg-neutral-800',
                                        )}
                                    >
                                        <Shuffle className="size-5" />
                                    </div>
                                    <div className="space-y-1">
                                        <span className="text-sm font-bold text-slate-900 dark:text-white">
                                            Acak (Latihan Stamina Mental)
                                        </span>
                                        <p className="text-xs leading-relaxed text-slate-600 dark:text-slate-400">
                                            Urutan ke-7 subtes diacak secara otomatis saat sesi dimulai untuk melatih kesiapan fokus di segala kondisi.
                                        </p>
                                    </div>
                                </button>
                            </div>

                            <div className="mt-6 border-t border-slate-100 pt-5 dark:border-neutral-800">
                                {isCompleted && existing_session ? (
                                    <Button
                                        asChild
                                        className="h-12 w-full rounded-xl bg-emerald-600 text-sm font-bold text-white hover:bg-emerald-700"
                                    >
                                        <Link
                                            href={tryoutResult(
                                                existing_session.token,
                                            )}
                                        >
                                            Lihat Hasil & Skor IRT Anda
                                        </Link>
                                    </Button>
                                ) : isInProgress && existing_session ? (
                                    <Button
                                        asChild
                                        className="h-12 w-full rounded-xl bg-amber-600 text-sm font-bold text-white hover:bg-amber-700"
                                    >
                                        <Link
                                            href={tryoutExam(
                                                existing_session.token,
                                            )}
                                        >
                                            <Play className="mr-2 size-4" />
                                            Lanjutkan Sesi Ujian Aktif
                                        </Link>
                                    </Button>
                                ) : (
                                    <Button
                                        type="submit"
                                        disabled={processing || tryout.is_closed}
                                        className="h-12 w-full rounded-xl bg-[#2563EB] text-sm font-bold text-white shadow-sm hover:bg-[#1D4ED8]"
                                    >
                                        <Play className="mr-2 size-4" />
                                        {processing
                                            ? 'Menyiapkan Ruang Ujian...'
                                            : 'Mulai Ujian Sekarang'}
                                    </Button>
                                )}
                            </div>
                        </form>
                    </div>
                </div>
            </div>
        </>
    );
}
