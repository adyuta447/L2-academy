'use client';

import Link from 'next/link';
import {
    ArrowLeft,
    Award,
    BarChart3,
    Binary,
    BookOpen,
    Brain,
    Calculator,
    Check,
    CheckCircle2,
    ChevronRight,
    Clock,
    FileSpreadsheet,
    Globe,
    HelpCircle,
    Info,
    Languages,
    Minus,
    PenTool,
    School,
    SlidersHorizontal,
    Target,
    TrendingUp,
    X,
} from 'lucide-react';
import { useMemo, useState } from 'react';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog';
import { cn } from '@/lib/utils';
import { profileEdit, tryoutEvaluation, tryoutHistory, tryoutIndex } from '@/routes';

interface SubtestScoreDetail {
    subtest_id: number;
    subtest_type: string;
    title: string;
    short_label: string;
    category: string;
    scaled_score?: number;
    irt_score?: number;
    national_mean?: number;
    correct_count: number;
    wrong_count: number;
    unanswered_count: number;
    total_questions?: number;
    question_count?: number;
    accuracy_percentage?: number;
    time_spent_seconds: number;
    avg_time_per_question?: number;
    status_label?: string;
}

interface PtnPredictionItem {
    university: string;
    major: string;
    jenjang?: string | null;
    passing_grade: number;
    probability_percent: number;
    status: string;
    badge_color: 'emerald' | 'blue' | 'amber' | 'rose';
    is_user_target?: boolean;
    choice_label?: string | null;
}

interface ResultProps {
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
        total_score: number;
        national_percentile?: number;
        accuracy_percentage: number;
        correct_count: number;
        wrong_count: number;
        unanswered_count: number;
        total_questions: number;
        total_time_seconds: number;
        average_time_per_question: number;
        started_at: string | null;
        completed_at: string | null;
    };
    subtest_scores: SubtestScoreDetail[];
    ptn_predictions?: PtnPredictionItem[];
}

function formatDuration(totalSeconds: number): string {
    const hours = Math.floor(totalSeconds / 3600);
    const minutes = Math.floor((totalSeconds % 3600) / 60);
    const seconds = totalSeconds % 60;
    if (hours > 0) {
        return `${hours}j ${minutes}m ${seconds}s`;
    }
    return `${minutes}m ${seconds}s`;
}

function getSubtestCode(type: string, fallback: string): string {
    const t = type.toLowerCase();
    if (t.includes('penalaran_umum') || t === 'pu') return 'PU';
    if (t.includes('pengetahuan_umum') || t === 'ppu') return 'PPU';
    if (t.includes('pemahaman_bacaan') || t === 'pbm') return 'PBM';
    if (t.includes('kuantitatif') || t === 'pk') return 'PK';
    if (t.includes('indonesia') || t === 'lbi') return 'LBI';
    if (t.includes('inggris') || t === 'lbe') return 'LBE';
    if (t.includes('matematika') || t === 'pm') return 'PM';
    return fallback || 'SUB';
}

interface SubtestMeta {
    code: string;
    Icon: React.ComponentType<{ className?: string }>;
    containerClass: string;
    badgeClass: string;
}

function getSubtestMeta(type: string, fallback: string): SubtestMeta {
    const code = getSubtestCode(type, fallback);

    switch (code) {
        case 'PU':
            return {
                code,
                Icon: Brain,
                containerClass:
                    'border-purple-200 bg-purple-50 text-purple-600 dark:border-purple-800/60 dark:bg-purple-950/40 dark:text-purple-400',
                badgeClass:
                    'bg-purple-100/80 text-purple-700 dark:bg-purple-900/50 dark:text-purple-300',
            };
        case 'PPU':
            return {
                code,
                Icon: BookOpen,
                containerClass:
                    'border-sky-200 bg-sky-50 text-sky-600 dark:border-sky-800/60 dark:bg-sky-950/40 dark:text-sky-400',
                badgeClass:
                    'bg-sky-100/80 text-sky-700 dark:bg-sky-900/50 dark:text-sky-300',
            };
        case 'PBM':
            return {
                code,
                Icon: PenTool,
                containerClass:
                    'border-amber-200 bg-amber-50 text-amber-600 dark:border-amber-800/60 dark:bg-amber-950/40 dark:text-amber-400',
                badgeClass:
                    'bg-amber-100/80 text-amber-700 dark:bg-amber-900/50 dark:text-amber-300',
            };
        case 'PK':
            return {
                code,
                Icon: Calculator,
                containerClass:
                    'border-emerald-200 bg-emerald-50 text-emerald-600 dark:border-emerald-800/60 dark:bg-emerald-950/40 dark:text-emerald-400',
                badgeClass:
                    'bg-emerald-100/80 text-emerald-700 dark:bg-emerald-900/50 dark:text-emerald-300',
            };
        case 'LBI':
            return {
                code,
                Icon: Languages,
                containerClass:
                    'border-rose-200 bg-rose-50 text-rose-600 dark:border-rose-800/60 dark:bg-rose-950/40 dark:text-rose-400',
                badgeClass:
                    'bg-rose-100/80 text-rose-700 dark:bg-rose-900/50 dark:text-rose-300',
            };
        case 'LBE':
            return {
                code,
                Icon: Globe,
                containerClass:
                    'border-blue-200 bg-blue-50 text-blue-600 dark:border-blue-800/60 dark:bg-blue-950/40 dark:text-blue-400',
                badgeClass:
                    'bg-blue-100/80 text-blue-700 dark:bg-blue-900/50 dark:text-blue-300',
            };
        case 'PM':
            return {
                code,
                Icon: Binary,
                containerClass:
                    'border-indigo-200 bg-indigo-50 text-indigo-600 dark:border-indigo-800/60 dark:bg-indigo-950/40 dark:text-indigo-400',
                badgeClass:
                    'bg-indigo-100/80 text-indigo-700 dark:bg-indigo-900/50 dark:text-indigo-300',
            };
        default:
            return {
                code,
                Icon: BookOpen,
                containerClass:
                    'border-slate-200 bg-slate-50 text-slate-600 dark:border-neutral-700 dark:bg-neutral-800 dark:text-neutral-300',
                badgeClass:
                    'bg-slate-100 text-slate-700 dark:bg-neutral-800 dark:text-neutral-300',
            };
    }
}

function getUniversityBadge(universityName: string): string {
    const u = universityName.toLowerCase();
    if (u.includes('indonesia') && !u.includes('pendidikan')) return 'UI';
    if (u.includes('sepuluh nopember') || u.includes('its')) return 'ITS';
    if (u.includes('bandung') || u.includes('itb')) return 'ITB';
    if (u.includes('gadjah') || u.includes('ugm')) return 'UGM';
    if (u.includes('airlangga') || u.includes('unair')) return 'UNAIR';
    if (u.includes('diponegoro') || u.includes('undip')) return 'UNDIP';
    if (u.includes('brawijaya') || u.includes('ub')) return 'UB';
    if (u.includes('padjadjaran') || u.includes('unpad')) return 'UNPAD';

    const words = universityName.split(/\s+/).filter((w) => w.length > 2);
    if (words.length >= 2) {
        return words
            .slice(0, 3)
            .map((w) => w[0].toUpperCase())
            .join('');
    }
    return 'PTN';
}

export default function TryoutResultPage({
    tryout,
    session,
    subtest_scores = [],
    ptn_predictions = [],
}: ResultProps) {
    const [selectedCategory, setSelectedCategory] = useState<
        'all' | 'tps' | 'literasi'
    >('all');
    const [selectedStatSubtest, setSelectedStatSubtest] =
        useState<SubtestScoreDetail | null>(null);

    const totalScore = Number(session.total_score ?? 0);
    const percentile = Math.min(
        99.9,
        Math.max(1, Number(session.national_percentile ?? 50)),
    );

    const scoreProgressPercent = Math.min(
        100,
        Math.max(0, ((totalScore - 200) / 800) * 100),
    );

    const targetItems = useMemo(() => {
        return (ptn_predictions || []).filter(
            (p) => Boolean(p.university) && p.is_user_target !== false,
        );
    }, [ptn_predictions]);

    const filteredSubtests = useMemo(() => {
        if (selectedCategory === 'tps') {
            return subtest_scores.filter(
                (s) =>
                    s.category.toLowerCase().includes('tps') ||
                    s.category.toLowerCase().includes('skolastik') ||
                    ['penalaran_umum', 'pengetahuan_umum', 'pemahaman_bacaan', 'pengetahuan_kuantitatif'].includes(s.subtest_type.toLowerCase()),
            );
        }
        if (selectedCategory === 'literasi') {
            return subtest_scores.filter(
                (s) =>
                    s.category.toLowerCase().includes('literasi') ||
                    ['literasi_indonesia', 'literasi_inggris', 'penalaran_matematika'].includes(s.subtest_type.toLowerCase()),
            );
        }
        return subtest_scores;
    }, [subtest_scores, selectedCategory]);

    const totalAnswered =
        session.correct_count + session.wrong_count;
    const correctRatio = session.total_questions > 0
        ? (session.correct_count / session.total_questions) * 100
        : 0;
    const wrongRatio = session.total_questions > 0
        ? (session.wrong_count / session.total_questions) * 100
        : 0;
    const unansweredRatio = session.total_questions > 0
        ? (session.unanswered_count / session.total_questions) * 100
        : 0;

    return (
        <>
            <title>{`Laporan Hasil & Skor IRT • ${tryout.title} | L2 Academy`}</title>

            <div className="min-h-screen bg-[#F8FAFC] pb-16 text-[#0F172A] antialiased dark:bg-neutral-950 dark:text-neutral-100">
                <div className="border-b border-slate-200 bg-white dark:border-neutral-800 dark:bg-neutral-900">
                    <div className="mx-auto flex max-w-7xl flex-col gap-4 px-4 py-4 sm:flex-row sm:items-center sm:justify-between sm:px-6">
                        <div className="flex items-center gap-3">
                            <Link
                                href={tryoutIndex()}
                                className="flex size-9 items-center justify-center rounded-lg border border-slate-200 bg-white text-slate-600 transition hover:bg-slate-50 hover:text-slate-900 dark:border-neutral-800 dark:bg-neutral-900 dark:text-neutral-400 dark:hover:bg-neutral-800 dark:hover:text-white"
                                title="Kembali ke Katalog Try Out"
                            >
                                <ArrowLeft className="size-4" />
                            </Link>
                            <div className="min-w-0">
                                <div className="flex items-center gap-2">
                                    <span className="inline-flex items-center rounded-md bg-blue-50 px-2 py-0.5 text-[11px] font-semibold text-blue-700 dark:bg-blue-950/60 dark:text-blue-300">
                                        IRT 3-PL Model
                                    </span>
                                    <span className="text-xs text-slate-400">•</span>
                                    <span className="text-xs font-medium text-slate-500 dark:text-neutral-400">
                                        Evaluasi Selesai
                                    </span>
                                </div>
                                <h1 className="mt-0.5 truncate text-lg font-bold tracking-tight text-slate-900 sm:text-xl dark:text-white">
                                    {tryout.title}
                                </h1>
                            </div>
                        </div>

                        <div className="flex items-center gap-2.5">
                            <Button
                                asChild
                                variant="outline"
                                className="h-9 rounded-lg border-slate-200 bg-white px-3.5 text-xs font-semibold text-slate-700 shadow-2xs hover:bg-slate-50 dark:border-neutral-800 dark:bg-neutral-900 dark:text-neutral-200 dark:hover:bg-neutral-800"
                            >
                                <Link href={tryoutHistory()}>
                                    <Award className="mr-1.5 size-3.5 text-slate-500" />
                                     Riwayat
                                </Link>
                            </Button>
                            <Button
                                asChild
                                className="h-9 rounded-lg bg-[#2563EB] px-4 text-xs font-semibold text-white shadow-2xs hover:bg-[#1D4ED8]"
                            >
                                <Link href={tryoutEvaluation(session.token)}>
                                    <BookOpen className="mr-1.5 size-3.5" />
                                    Buka Pembahasan
                                </Link>
                            </Button>
                        </div>
                    </div>
                </div>

                <div className="mx-auto max-w-7xl px-4 py-6 sm:px-6">
                    <div className="mb-6 overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-2xs dark:border-neutral-800 dark:bg-neutral-900">
                        <div className="grid grid-cols-1 divide-y divide-slate-100 md:grid-cols-12 md:divide-y-0 md:divide-x dark:divide-neutral-800">
                            <div className="p-5 sm:p-6 md:col-span-4">
                                <div className="flex items-center justify-between">
                                    <span className="text-xs font-semibold tracking-wider text-slate-500 uppercase dark:text-neutral-400">
                                        Skor IRT Keseluruhan
                                    </span>
                                    <span className="rounded bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] font-bold text-slate-600 dark:bg-neutral-800 dark:text-neutral-300">
                                        Skala 200–1000
                                    </span>
                                </div>

                                <div className="mt-3 flex items-baseline gap-2">
                                    <span className="font-mono text-4xl font-extrabold tracking-tight text-slate-900 tabular-nums sm:text-5xl dark:text-white">
                                        {Math.round(totalScore)}
                                    </span>
                                    <span className="font-mono text-sm font-semibold text-slate-400 dark:text-neutral-500">
                                        / 1000
                                    </span>
                                </div>

                                <div className="mt-4">
                                    <div className="relative h-2 w-full overflow-hidden rounded-full bg-slate-100 dark:bg-neutral-800">
                                        <div
                                            className="h-full rounded-full bg-[#2563EB] transition-all duration-700 ease-out"
                                            style={{
                                                width: `${scoreProgressPercent}%`,
                                            }}
                                        />
                                    </div>
                                    <div className="mt-1.5 flex justify-between font-mono text-[10px] text-slate-400 dark:text-neutral-500">
                                        <span>200</span>
                                        <span>500 (Rerata)</span>
                                        <span>700 (Target Unggulan)</span>
                                        <span>1000</span>
                                    </div>
                                </div>

                                <div className="mt-4 flex items-center gap-2">
                                    <span className="inline-flex items-center rounded-md bg-emerald-50 px-2 py-1 text-xs font-semibold text-emerald-700 dark:bg-emerald-950/50 dark:text-emerald-300">
                                        <TrendingUp className="mr-1 size-3" />
                                        Top {(100 - percentile).toFixed(0)}%
                                        Nasional
                                    </span>
                                    <span className="text-xs text-slate-500 dark:text-neutral-400">
                                        Persentil ke-{percentile.toFixed(1)}
                                    </span>
                                </div>
                            </div>

                            <div className="p-5 sm:p-6 md:col-span-4">
                                <div className="flex items-center justify-between">
                                    <span className="text-xs font-semibold tracking-wider text-slate-500 uppercase dark:text-neutral-400">
                                        Komposisi Jawaban
                                    </span>
                                    <span className="font-mono text-xs font-bold text-slate-600 dark:text-neutral-300">
                                        {session.total_questions} Soal
                                    </span>
                                </div>

                                <div className="mt-3 flex items-baseline gap-2">
                                    <span className="font-mono text-4xl font-extrabold tracking-tight text-slate-900 tabular-nums sm:text-5xl dark:text-white">
                                        {session.accuracy_percentage}%
                                    </span>
                                    <span className="text-xs font-medium text-slate-500 dark:text-neutral-400">
                                        Tingkat Akurasi
                                    </span>
                                </div>

                                <div className="mt-4 flex h-2 w-full overflow-hidden rounded-full bg-slate-100 dark:bg-neutral-800">
                                    <div
                                        className="h-full bg-emerald-500 transition-all duration-500"
                                        style={{ width: `${correctRatio}%` }}
                                        title={`Benar: ${session.correct_count} soal`}
                                    />
                                    <div
                                        className="h-full bg-rose-500 transition-all duration-500"
                                        style={{ width: `${wrongRatio}%` }}
                                        title={`Salah: ${session.wrong_count} soal`}
                                    />
                                    <div
                                        className="h-full bg-slate-300 dark:bg-neutral-600 transition-all duration-500"
                                        style={{ width: `${unansweredRatio}%` }}
                                        title={`Kosong: ${session.unanswered_count} soal`}
                                    />
                                </div>

                                <div className="mt-3.5 grid grid-cols-3 gap-2 text-center">
                                    <div className="rounded-lg bg-emerald-50/70 p-2 text-emerald-800 dark:bg-emerald-950/40 dark:text-emerald-300">
                                        <div className="flex items-center justify-center gap-1 font-mono text-sm font-bold tabular-nums">
                                            <Check className="size-3.5 stroke-[2.5]" />
                                            {session.correct_count}
                                        </div>
                                        <div className="mt-0.5 text-[10px] font-medium text-emerald-600 dark:text-emerald-400">
                                            Benar
                                        </div>
                                    </div>
                                    <div className="rounded-lg bg-rose-50/70 p-2 text-rose-800 dark:bg-rose-950/40 dark:text-rose-300">
                                        <div className="flex items-center justify-center gap-1 font-mono text-sm font-bold tabular-nums">
                                            <X className="size-3.5 stroke-[2.5]" />
                                            {session.wrong_count}
                                        </div>
                                        <div className="mt-0.5 text-[10px] font-medium text-rose-600 dark:text-rose-400">
                                            Salah
                                        </div>
                                    </div>
                                    <div className="rounded-lg bg-slate-100/70 p-2 text-slate-700 dark:bg-neutral-800/60 dark:text-neutral-300">
                                        <div className="flex items-center justify-center gap-1 font-mono text-sm font-bold tabular-nums">
                                            <Minus className="size-3.5 stroke-[2.5]" />
                                            {session.unanswered_count}
                                        </div>
                                        <div className="mt-0.5 text-[10px] font-medium text-slate-500 dark:text-neutral-400">
                                            Kosong
                                        </div>
                                    </div>
                                </div>
                            </div>

                            <div className="p-5 sm:p-6 md:col-span-4">
                                <span className="text-xs font-semibold tracking-wider text-slate-500 uppercase dark:text-neutral-400">
                                    Efisiensi Pengerjaan
                                </span>

                                <div className="mt-3 space-y-3">
                                    <div className="flex items-center justify-between rounded-lg border border-slate-100 bg-[#F8FAFC] p-2.5 dark:border-neutral-800 dark:bg-neutral-800/40">
                                        <div className="flex items-center gap-2">
                                            <Clock className="size-4 text-slate-500" />
                                            <span className="text-xs font-medium text-slate-600 dark:text-neutral-300">
                                                Total Waktu
                                            </span>
                                        </div>
                                        <span className="font-mono text-sm font-bold text-slate-900 tabular-nums dark:text-white">
                                            {formatDuration(
                                                session.total_time_seconds,
                                            )}
                                        </span>
                                    </div>

                                    <div className="flex items-center justify-between rounded-lg border border-slate-100 bg-[#F8FAFC] p-2.5 dark:border-neutral-800 dark:bg-neutral-800/40">
                                        <div className="flex items-center gap-2">
                                            <SlidersHorizontal className="size-4 text-slate-500" />
                                            <span className="text-xs font-medium text-slate-600 dark:text-neutral-300">
                                                Rerata Waktu / Soal
                                            </span>
                                        </div>
                                        <span className="font-mono text-sm font-bold text-slate-900 tabular-nums dark:text-white">
                                            {session.average_time_per_question}s
                                        </span>
                                    </div>

                                    <div className="flex items-center justify-between rounded-lg border border-slate-100 bg-[#F8FAFC] p-2.5 dark:border-neutral-800 dark:bg-neutral-800/40">
                                        <div className="flex items-center gap-2">
                                            <Target className="size-4 text-slate-500" />
                                            <span className="text-xs font-medium text-slate-600 dark:text-neutral-300">
                                                Tingkat Partisipasi
                                            </span>
                                        </div>
                                        <span className="font-mono text-sm font-bold text-slate-900 tabular-nums dark:text-white">
                                            {(
                                                (totalAnswered /
                                                    Math.max(
                                                        1,
                                                        session.total_questions,
                                                    )) *
                                                100
                                            ).toFixed(0)}
                                            % Terisi
                                        </span>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>

                    <div className="mb-8 rounded-2xl border border-slate-200 bg-white p-5 sm:p-6 shadow-2xs dark:border-neutral-800 dark:bg-neutral-900">
                        <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                            <div>
                                <div className="flex items-center gap-2">
                                    <School className="size-4 text-[#2563EB]" />
                                    <h2 className="text-base font-bold tracking-tight text-slate-900 sm:text-lg dark:text-white">
                                        Analisis Daya Saing Target PTN & Program Studi
                                    </h2>
                                </div>
                                
                            </div>
                            <Button
                                asChild
                                variant="outline"
                                className="h-8 w-fit rounded-lg border-slate-200 text-xs font-semibold text-slate-700 hover:bg-slate-50 dark:border-neutral-800 dark:text-neutral-300"
                            >
                                <Link href={profileEdit()}>
                                    Kelola Target PTN
                                    <ChevronRight className="ml-1 size-3.5" />
                                </Link>
                            </Button>
                        </div>

                        {targetItems.length === 0 ? (
                            <div className="mt-4 rounded-xl border border-dashed border-slate-200 p-8 text-center dark:border-neutral-800">
                                <School className="mx-auto size-8 text-slate-300 dark:text-neutral-600" />
                                <h3 className="mt-2 text-sm font-bold text-slate-800 dark:text-neutral-200">
                                    Target PTN & Program Studi Belum Diatur
                                </h3>
                                <p className="mt-1 text-xs text-slate-500 dark:text-neutral-400">
                                    Atur hingga 4 program studi pilihan kampus impianmu di profil untuk melihat proyeksi peluang kelulusan secara otomatis.
                                </p>
                                <Button
                                    asChild
                                    className="mt-4 h-8 rounded-lg bg-[#2563EB] text-xs font-semibold text-white hover:bg-[#1D4ED8]"
                                >
                                    <Link href={profileEdit()}>Atur Target Sekarang</Link>
                                </Button>
                            </div>
                        ) : (
                            <div
                                className={cn(
                                    'mt-5 grid grid-cols-1 gap-4',
                                    targetItems.length > 1
                                        ? 'md:grid-cols-2'
                                        : 'max-w-2xl',
                                )}
                            >
                                {targetItems.map((pred, idx) => {
                                    const uniBadge = getUniversityBadge(pred.university);
                                    const scoreDiff = Math.round(totalScore - pred.passing_grade);
                                    const isAbove = scoreDiff >= 0;

                                    return (
                                        <div
                                            key={idx}
                                            className="flex flex-col justify-between rounded-xl border border-slate-200 bg-[#F8FAFC] p-4.5 transition hover:border-slate-300 dark:border-neutral-800 dark:bg-neutral-800/40"
                                        >
                                            <div>
                                                <div className="flex items-center justify-between">
                                                    <div className="flex items-center gap-1.5">
                                                        <span className="inline-flex items-center rounded-md bg-white px-2 py-0.5 text-[10px] font-bold tracking-wider text-slate-600 uppercase shadow-2xs dark:bg-neutral-900 dark:text-neutral-300">
                                                            {pred.choice_label || `Pilihan ${idx + 1}`}
                                                        </span>
                                                        {pred.jenjang && (
                                                            <span className="rounded-md border border-slate-200 bg-white px-1.5 py-0.5 font-mono text-[10px] font-bold text-slate-500 uppercase dark:border-neutral-700 dark:bg-neutral-900">
                                                                {pred.jenjang}
                                                            </span>
                                                        )}
                                                    </div>
                                                    <span className="rounded-md border border-slate-200 bg-white px-2 py-0.5 font-mono text-xs font-extrabold text-[#2563EB] dark:border-neutral-700 dark:bg-neutral-900">
                                                        {uniBadge}
                                                    </span>
                                                </div>

                                                <div className="mt-3">
                                                    <h3 className="line-clamp-1 text-sm font-bold text-slate-900 uppercase dark:text-white">
                                                        {pred.major}
                                                    </h3>
                                                    <p className="mt-0.5 line-clamp-1 text-xs font-medium text-slate-500 dark:text-neutral-400">
                                                        {pred.university}
                                                    </p>
                                                </div>

                                                <div className="mt-4 rounded-lg border border-slate-200/70 bg-white p-3 dark:border-neutral-700/60 dark:bg-neutral-900/60">
                                                    <div className="flex items-center justify-between text-xs">
                                                        <div>
                                                            <div className="text-[11px] text-slate-400">
                                                                Skor Kamu
                                                            </div>
                                                            <div className="font-mono text-base font-extrabold text-slate-900 tabular-nums dark:text-white">
                                                                {Math.round(totalScore)}
                                                            </div>
                                                        </div>
                                                        <div className="text-center font-mono text-xs font-bold text-slate-300 dark:text-neutral-600">
                                                            vs
                                                        </div>
                                                        <div className="text-right">
                                                            <div className="text-[11px] text-slate-400">
                                                                Passing Grade
                                                            </div>
                                                            <div className="font-mono text-base font-extrabold text-slate-700 tabular-nums dark:text-neutral-300">
                                                                {pred.passing_grade}
                                                            </div>
                                                        </div>
                                                    </div>

                                                    <div className="mt-2.5 flex items-center justify-between border-t border-slate-100 pt-2 text-[11px] dark:border-neutral-800">
                                                        <span className="text-slate-500">
                                                            Selisih Ambang Batas:
                                                        </span>
                                                        <span
                                                            className={cn(
                                                                'font-mono font-bold tabular-nums',
                                                                isAbove
                                                                    ? 'text-emerald-600 dark:text-emerald-400'
                                                                    : 'text-amber-600 dark:text-amber-400',
                                                            )}
                                                        >
                                                            {isAbove ? `+${scoreDiff}` : scoreDiff}{' '}
                                                            Poin
                                                        </span>
                                                    </div>
                                                </div>
                                            </div>

                                            <div className="mt-4">
                                                <div className="flex items-center justify-between text-xs font-semibold">
                                                    <span className="text-slate-600 dark:text-neutral-300">
                                                        Peluang Lolos
                                                    </span>
                                                    <span
                                                        className={cn(
                                                            'font-mono font-bold',
                                                            pred.probability_percent >= 70
                                                                ? 'text-emerald-600 dark:text-emerald-400'
                                                                : pred.probability_percent >= 45
                                                                  ? 'text-blue-600 dark:text-blue-400'
                                                                  : 'text-amber-600 dark:text-amber-400',
                                                        )}
                                                    >
                                                        {pred.probability_percent}% • {pred.status}
                                                    </span>
                                                </div>
                                                <div className="mt-1.5 h-2 w-full overflow-hidden rounded-full bg-slate-200 dark:bg-neutral-700">
                                                    <div
                                                        className={cn(
                                                            'h-full rounded-full transition-all duration-500',
                                                            pred.probability_percent >= 70
                                                                ? 'bg-emerald-500'
                                                                : pred.probability_percent >= 45
                                                                  ? 'bg-blue-600'
                                                                  : 'bg-amber-500',
                                                        )}
                                                        style={{
                                                            width: `${Math.max(5, pred.probability_percent)}%`,
                                                        }}
                                                    />
                                                </div>
                                            </div>
                                        </div>
                                    );
                                })}
                            </div>
                        )}
                    </div>

                    <div className="space-y-4">
                        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                            

                            <div className="inline-flex rounded-lg border border-slate-200 bg-white p-1 text-xs dark:border-neutral-800 dark:bg-neutral-900">
                                <button
                                    type="button"
                                    onClick={() => setSelectedCategory('all')}
                                    className={cn(
                                        'rounded-md px-3 py-1 font-semibold transition',
                                        selectedCategory === 'all'
                                            ? 'bg-slate-900 text-white dark:bg-neutral-100 dark:text-neutral-900'
                                            : 'text-slate-600 hover:text-slate-900 dark:text-neutral-400 dark:hover:text-white',
                                    )}
                                >
                                    Semua ({subtest_scores.length})
                                </button>
                                <button
                                    type="button"
                                    onClick={() => setSelectedCategory('tps')}
                                    className={cn(
                                        'rounded-md px-3 py-1 font-semibold transition',
                                        selectedCategory === 'tps'
                                            ? 'bg-slate-900 text-white dark:bg-neutral-100 dark:text-neutral-900'
                                            : 'text-slate-600 hover:text-slate-900 dark:text-neutral-400 dark:hover:text-white',
                                    )}
                                >
                                    TPS (4)
                                </button>
                                <button
                                    type="button"
                                    onClick={() => setSelectedCategory('literasi')}
                                    className={cn(
                                        'rounded-md px-3 py-1 font-semibold transition',
                                        selectedCategory === 'literasi'
                                            ? 'bg-slate-900 text-white dark:bg-neutral-100 dark:text-neutral-900'
                                            : 'text-slate-600 hover:text-slate-900 dark:text-neutral-400 dark:hover:text-white',
                                    )}
                                >
                                    Literasi & PM (3)
                                </button>
                            </div>
                        </div>

                        <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
                            {filteredSubtests.map((sub) => {
                                const score = Math.round(
                                    Number(
                                        sub.irt_score ?? sub.scaled_score ?? 500,
                                    ),
                                );
                                const subMeta = getSubtestMeta(
                                    sub.subtest_type,
                                    sub.short_label,
                                );
                                const subCode = subMeta.code;
                                const SubIcon = subMeta.Icon;
                                const subTotal =
                                    sub.total_questions ??
                                    sub.question_count ??
                                    sub.correct_count +
                                        sub.wrong_count +
                                        sub.unanswered_count;
                                const subAccuracy = subTotal > 0
                                    ? Math.round(
                                          (sub.correct_count / subTotal) * 100,
                                      )
                                    : 0;
                                const subProgress = Math.min(
                                    100,
                                    Math.max(0, ((score - 200) / 800) * 100),
                                );

                                return (
                                    <div
                                        key={sub.subtest_id}
                                        className="flex flex-col justify-between rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs transition hover:border-slate-300 dark:border-neutral-800 dark:bg-neutral-900"
                                    >
                                        <div>
                                            <div className="flex items-center justify-between">
                                                <div className="flex items-center gap-2">
                                                    <span
                                                        className={cn(
                                                            'flex size-7 items-center justify-center rounded-md border shadow-2xs',
                                                            subMeta.containerClass,
                                                        )}
                                                        title={`${sub.title} (${subCode})`}
                                                    >
                                                        <SubIcon className="size-3.5" />
                                                    </span>
                                                    <span
                                                        className={cn(
                                                            'rounded px-1.5 py-0.5 font-mono text-[11px] font-bold',
                                                            subMeta.badgeClass,
                                                        )}
                                                    >
                                                        {subCode}
                                                    </span>
                                                    
                                                </div>
                                                <span className="font-mono text-xs font-semibold text-slate-500 dark:text-neutral-400">
                                                    {subTotal} Soal
                                                </span>
                                            </div>

                                            <h3 className="mt-3 line-clamp-1 text-sm font-bold text-slate-900 dark:text-white">
                                                {sub.title}
                                            </h3>

                                            <div className="mt-3 rounded-xl border border-slate-100 bg-[#F8FAFC] p-3.5 dark:border-neutral-800 dark:bg-neutral-800/40">
                                                <div className="flex items-baseline justify-between">
                                                    <span className="text-[11px] font-medium text-slate-500 dark:text-neutral-400">
                                                        Skor IRT
                                                    </span>
                                                    <div className="flex items-baseline gap-1">
                                                        <span className="font-mono text-2xl font-black tracking-tight text-slate-900 tabular-nums dark:text-white">
                                                            {score}
                                                        </span>
                                                        <span className="font-mono text-[11px] text-slate-400">
                                                            / 1000
                                                        </span>
                                                    </div>
                                                </div>

                                                <div className="mt-2 h-1.5 w-full overflow-hidden rounded-full bg-slate-200 dark:bg-neutral-700">
                                                    <div
                                                        className="h-full rounded-full bg-[#2563EB]"
                                                        style={{
                                                            width: `${subProgress}%`,
                                                        }}
                                                    />
                                                </div>
                                            </div>

                                            <div className="mt-3 grid grid-cols-3 gap-1.5 text-center">
                                                <div className="rounded-lg bg-emerald-50/60 p-1.5 dark:bg-emerald-950/30">
                                                    <div className="font-mono text-xs font-bold text-emerald-700 dark:text-emerald-300">
                                                        {sub.correct_count}
                                                    </div>
                                                    <div className="text-[10px] text-emerald-600 dark:text-emerald-400">
                                                        Benar
                                                    </div>
                                                </div>
                                                <div className="rounded-lg bg-rose-50/60 p-1.5 dark:bg-rose-950/30">
                                                    <div className="font-mono text-xs font-bold text-rose-700 dark:text-rose-300">
                                                        {sub.wrong_count}
                                                    </div>
                                                    <div className="text-[10px] text-rose-600 dark:text-rose-400">
                                                        Salah
                                                    </div>
                                                </div>
                                                <div className="rounded-lg bg-slate-100/70 p-1.5 dark:bg-neutral-800/50">
                                                    <div className="font-mono text-xs font-bold text-slate-600 dark:text-neutral-300">
                                                        {sub.unanswered_count}
                                                    </div>
                                                    <div className="text-[10px] text-slate-500 dark:text-neutral-400">
                                                        Kosong
                                                    </div>
                                                </div>
                                            </div>

                                            <div className="mt-2.5 flex items-center justify-between text-[11px] text-slate-500 dark:text-neutral-400">
                                                <span>Akurasi: {subAccuracy}%</span>
                                                <span className="font-mono">
                                                    {formatDuration(
                                                        sub.time_spent_seconds,
                                                    )}
                                                </span>
                                            </div>
                                        </div>

                                        <div className="mt-4 grid grid-cols-2 gap-2 border-t border-slate-100 pt-3 dark:border-neutral-800">
                                            <Button
                                                type="button"
                                                variant="outline"
                                                onClick={() =>
                                                    setSelectedStatSubtest(sub)
                                                }
                                                className="h-8 rounded-lg border-slate-200 bg-white text-[11px] font-semibold text-slate-700 hover:bg-slate-50 dark:border-neutral-800 dark:bg-neutral-900 dark:text-neutral-300"
                                            >
                                                Statistik
                                            </Button>

                                            <Button
                                                asChild
                                                variant="outline"
                                                className="h-8 rounded-lg border-[#2563EB]/40 bg-blue-50/50 text-[11px] font-semibold text-[#2563EB] hover:bg-blue-100/60 dark:border-blue-900 dark:bg-blue-950/40 dark:text-blue-300"
                                            >
                                                <Link
                                                    href={tryoutEvaluation(
                                                        session.token,
                                                    )}
                                                >
                                                    Pembahasan
                                                </Link>
                                            </Button>
                                        </div>
                                    </div>
                                );
                            })}
                        </div>
                    </div>
                </div>
            </div>

            {selectedStatSubtest && (
                <Dialog
                    open={Boolean(selectedStatSubtest)}
                    onOpenChange={(open) => {
                        if (!open) setSelectedStatSubtest(null);
                    }}
                >
                    <DialogContent className="max-w-md rounded-2xl p-6 dark:border-neutral-800 dark:bg-neutral-900">
                        <DialogHeader>
                            {(() => {
                                const modalMeta = getSubtestMeta(
                                    selectedStatSubtest.subtest_type,
                                    selectedStatSubtest.short_label,
                                );
                                const ModalIcon = modalMeta.Icon;
                                return (
                                    <div className="flex items-center gap-3">
                                        <div
                                            className={cn(
                                                'flex size-10 items-center justify-center rounded-xl border shadow-2xs',
                                                modalMeta.containerClass,
                                            )}
                                        >
                                            <ModalIcon className="size-5" />
                                        </div>
                                        <div>
                                            <DialogTitle className="text-base font-bold text-slate-900 dark:text-white">
                                                Statistik Subtes: {selectedStatSubtest.title}
                                            </DialogTitle>
                                            <DialogDescription className="mt-0.5 flex items-center gap-1.5 text-xs text-slate-500">
                                                <span
                                                    className={cn(
                                                        'rounded px-1.5 py-0.5 font-mono text-[10px] font-bold',
                                                        modalMeta.badgeClass,
                                                    )}
                                                >
                                                    {modalMeta.code}
                                                </span>
                                                <span>•</span>
                                                <span>{selectedStatSubtest.category}</span>
                                                <span>•</span>
                                                <span>Standar SNPMB</span>
                                            </DialogDescription>
                                        </div>
                                    </div>
                                );
                            })()}
                        </DialogHeader>

                        <div className="my-3 space-y-2 rounded-xl bg-slate-50 p-4 text-xs dark:bg-neutral-800/60">
                            <div className="flex justify-between border-b border-slate-200/60 py-1.5 dark:border-neutral-700/60">
                                <span className="text-slate-500">Skor IRT Subtes</span>
                                <span className="font-mono text-sm font-extrabold text-[#2563EB] dark:text-blue-400">
                                    {Math.round(
                                        Number(
                                            selectedStatSubtest.irt_score ??
                                                selectedStatSubtest.scaled_score ??
                                                500,
                                        ),
                                    )}
                                </span>
                            </div>

                            <div className="flex justify-between border-b border-slate-200/60 py-1.5 dark:border-neutral-700/60">
                                <span className="text-slate-500">Jawaban Benar</span>
                                <span className="font-mono font-bold text-emerald-600 dark:text-emerald-400">
                                    {selectedStatSubtest.correct_count} Soal
                                </span>
                            </div>

                            <div className="flex justify-between border-b border-slate-200/60 py-1.5 dark:border-neutral-700/60">
                                <span className="text-slate-500">Jawaban Salah</span>
                                <span className="font-mono font-bold text-rose-600 dark:text-rose-400">
                                    {selectedStatSubtest.wrong_count} Soal
                                </span>
                            </div>

                            <div className="flex justify-between border-b border-slate-200/60 py-1.5 dark:border-neutral-700/60">
                                <span className="text-slate-500">Tidak Dijawab (Kosong)</span>
                                <span className="font-mono font-bold text-slate-500">
                                    {selectedStatSubtest.unanswered_count} Soal
                                </span>
                            </div>

                            <div className="flex justify-between border-b border-slate-200/60 py-1.5 dark:border-neutral-700/60">
                                <span className="text-slate-500">Waktu Pengerjaan</span>
                                <span className="font-mono font-bold text-slate-800 dark:text-white">
                                    {formatDuration(
                                        selectedStatSubtest.time_spent_seconds,
                                    )}
                                </span>
                            </div>

                            <div className="flex justify-between py-1.5">
                                <span className="text-slate-500">Rata-rata Waktu / Soal</span>
                                <span className="font-mono font-bold text-slate-800 dark:text-white">
                                    {selectedStatSubtest.avg_time_per_question ?? 0}s
                                </span>
                            </div>
                        </div>

                        <div className="flex gap-2">
                            <Button
                                variant="outline"
                                onClick={() => setSelectedStatSubtest(null)}
                                className="flex-1 rounded-lg text-xs"
                            >
                                Tutup
                            </Button>
                            <Button
                                asChild
                                className="flex-1 rounded-lg bg-[#2563EB] text-xs font-semibold text-white hover:bg-[#1D4ED8]"
                            >
                                <Link href={tryoutEvaluation(session.token)}>
                                    Buka Pembahasan
                                </Link>
                            </Button>
                        </div>
                    </DialogContent>
                </Dialog>
            )}
        </>
    );
}

