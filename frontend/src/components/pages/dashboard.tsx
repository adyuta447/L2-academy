'use client';

import Link from 'next/link';
import { useUser } from '@/hooks/use-user';
import {
    ArrowRight,
    Award,
    BookOpenCheck,
    CheckCircle2,
    Clock,
    FileQuestion,
    FolderKanban,
    GraduationCap,
    Layers,
    PlayCircle,
    Plus,
    Sparkles,
    TrendingUp,
} from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { adminSubtestsIndex, adminTryoutsCreate, adminTryoutsEdit, adminTryoutsIndex, dashboard, profileEdit, tryoutEvaluation, tryoutExam, tryoutHistory, tryoutIndex, tryoutResult, tryoutShow } from '@/routes';

interface TryoutItem {
    id: number;
    code: string;
    title: string;
    description: string | null;
    start_at: string | null;
    end_at: string | null;
    is_active: boolean;
    is_closed: boolean;
    is_upcoming: boolean;
    questions_count: number;
    actual_questions_count: number;
    subtests_count: number;
    duration_minutes: number;
    sessions_count: number;
    existing_session: {
        token: string;
        status: string;
        total_score: number | null;
    } | null;
}

interface RecentHistoryItem {
    id: number;
    total_score: number;
    correct_count: number;
    wrong_count: number;
    unanswered_count: number;
    completed_at: string | null;
    tryout: {
        id: number;
        code: string;
        title: string;
    } | null;
    session_token: string | null;
}

interface AdminStats {
    total_tryouts: number;
    active_tryouts: number;
    total_questions: number;
    completed_sessions: number;
    national_average: number;
}

interface AdminTryoutRow {
    id: number;
    code: string;
    title: string;
    start_at: string | null;
    end_at: string | null;
    is_active: boolean;
    questions_count: number;
    subtests_count: number;
    sessions_count: number;
}

interface DashboardProps {
    tryouts: TryoutItem[];
    recent_histories: RecentHistoryItem[];
    admin_stats: AdminStats | null;
    admin_tryouts: AdminTryoutRow[];
}

export default function Dashboard({
    tryouts = [],
    recent_histories = [],
    admin_stats = null,
    admin_tryouts = [],
}: DashboardProps) {
    const user = useUser();
    const isAdmin = user.role === 'admin';

    const bestScore =
        recent_histories.length > 0
            ? Math.max(...recent_histories.map((h) => h.total_score))
            : null;
    const avgScore =
        recent_histories.length > 0
            ? Math.round(
                  recent_histories.reduce((acc, h) => acc + h.total_score, 0) /
                      recent_histories.length,
              )
            : null;

    return (
        <>
            <div className="flex h-full flex-1 flex-col gap-6 overflow-x-auto p-4 md:p-6 ">
                <div className="flex flex-col justify-between gap-4 rounded-2xl bg-white p-6 shadow-xs md:flex-row md:items-center dark:border-neutral-800 dark:bg-neutral-900">
                    <div className="space-y-1">
                        
                        <h1 className="text-2xl font-bold tracking-tight text-slate-900 dark:text-white">
                            Selamat datang, {user.name}!
                        </h1>
                        <p className="text-sm text-slate-600 dark:text-slate-400">
                            {isAdmin
                                ? 'Kelola paket Try Out UTBK, 7 subtes standar SNPMB, butir soal, kunci jawaban, dan pembahasan dari satu tempat.'
                                : 'Siapkan diri menghadapi 7 subtes UTBK-SNBT dengan sistem penguncian subtes dan penilaian Item Response Theory (IRT).'}
                        </p>
                    </div>
                    <div className="flex flex-wrap items-center gap-3">
                        {isAdmin ? (
                            <>
                                <Button
                                    asChild
                                    variant="outline"
                                    className="rounded-xl border-slate-200"
                                >
                                    <Link href={adminTryoutsIndex()}>
                                        <FolderKanban className="mr-2 size-4" />
                                        Kelola Semua Paket
                                    </Link>
                                </Button>
                                <Button
                                    asChild
                                    className="rounded-xl bg-[#2563EB] text-white hover:bg-[#1D4ED8]"
                                >
                                    <Link href={adminTryoutsCreate()}>
                                        <Plus className="mr-2 size-4" />
                                        Buat Paket Try Out
                                    </Link>
                                </Button>
                            </>
                        ) : (
                            <>
                                <Button
                                    asChild
                                    variant="outline"
                                    className="rounded-xl border-slate-200"
                                >
                                    <Link href={tryoutHistory()}>
                                        Riwayat & Grafik Skor
                                    </Link>
                                </Button>
                                <Button
                                    asChild
                                    className="rounded-xl bg-[#2563EB] text-white hover:bg-[#1D4ED8]"
                                >
                                    <Link href={tryoutIndex()}>
                                        Paket Try Out
                                        <ArrowRight className="ml-2 size-4" />
                                    </Link>
                                </Button>
                            </>
                        )}
                    </div>
                </div>

                {isAdmin && admin_stats ? (
                    <div className="grid auto-rows-min gap-4 md:grid-cols-3">
                        <div className="flex flex-col justify-between rounded-2xl border border-slate-200 bg-white p-5 shadow-xs dark:border-neutral-800 dark:bg-neutral-900">
                            <div className="flex items-center justify-between">
                                <span className="text-xs font-semibold tracking-wider text-slate-500 uppercase">
                                    Total Paket Try Out
                                </span>
                                <div className="flex size-10 items-center justify-center rounded-xl bg-blue-50 text-[#2563EB] dark:bg-blue-950/50">
                                    <Layers className="size-5" />
                                </div>
                            </div>
                            <div className="mt-4">
                                <div className="text-3xl font-extrabold text-slate-900 dark:text-white">
                                    {admin_stats.total_tryouts}
                                </div>
                                <p className="mt-1 text-xs font-medium text-emerald-600 dark:text-emerald-400">
                                    {admin_stats.active_tryouts} paket berstatus aktif
                                </p>
                            </div>
                        </div>

                        <div className="flex flex-col justify-between rounded-2xl border border-slate-200 bg-white p-5 shadow-xs dark:border-neutral-800 dark:bg-neutral-900">
                            <div className="flex items-center justify-between">
                                <span className="text-xs font-semibold tracking-wider text-slate-500 uppercase">
                                    Bank Soal & Pembahasan
                                </span>
                                <div className="flex size-10 items-center justify-center rounded-xl bg-indigo-50 text-indigo-600 dark:bg-indigo-950/50">
                                    <FileQuestion className="size-5" />
                                </div>
                            </div>
                            <div className="mt-4">
                                <div className="text-3xl font-extrabold text-slate-900 dark:text-white">
                                    {admin_stats.total_questions}
                                </div>
                                <p className="mt-1 text-xs text-slate-500">
                                    Butir soal tersebar di 7 subtes UTBK-SNBT
                                </p>
                            </div>
                        </div>

                        <div className="flex flex-col justify-between rounded-2xl border border-slate-200 bg-white p-5 shadow-xs dark:border-neutral-800 dark:bg-neutral-900">
                            <div className="flex items-center justify-between">
                                <span className="text-xs font-semibold tracking-wider text-slate-500 uppercase">
                                    Rata-rata IRT Nasional
                                </span>
                                <div className="flex size-10 items-center justify-center rounded-xl bg-emerald-50 text-emerald-600 dark:bg-emerald-950/50">
                                    <TrendingUp className="size-5" />
                                </div>
                            </div>
                            <div className="mt-4">
                                <div className="text-3xl font-extrabold text-slate-900 dark:text-white">
                                    {admin_stats.national_average > 0
                                        ? admin_stats.national_average.toFixed(1)
                                        : '550.0'}
                                </div>
                                <p className="mt-1 text-xs text-slate-500">
                                    Dari {admin_stats.completed_sessions} sesi ujian selesai
                                </p>
                            </div>
                        </div>
                    </div>
                ) : (
                    <div>
                        

                        

                        
                    </div>
                )}

                {isAdmin && (
                    <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs dark:border-neutral-800 dark:bg-neutral-900">
                        <div className="mb-4 flex flex-col justify-between gap-2 sm:flex-row sm:items-center">
                            <div>
                                <h2 className="text-lg font-bold text-slate-900 dark:text-white">
                                    Manajemen Paket Try Out UTBK
                                </h2>
                                <p className="text-xs text-slate-500">
                                    Klik &ldquo;Kelola 7 Subtes & Soal&rdquo; untuk menambah/mengubah butir soal, opsi jawaban, dan pembahasan.
                                </p>
                            </div>
                            <Button
                                asChild
                                variant="outline"
                                size="sm"
                                className="rounded-xl"
                            >
                                <Link href={adminTryoutsIndex()}>
                                    Lihat Semua Paket
                                </Link>
                            </Button>
                        </div>

                        <div className="overflow-x-auto">
                            <table className="w-full text-left text-sm">
                                <thead>
                                    <tr className="border-b border-slate-100 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-neutral-800">
                                        <th className="pb-3 pr-4">Kode</th>
                                        <th className="pb-3 pr-4">Nama Paket</th>
                                        <th className="pb-3 pr-4">Status</th>
                                        <th className="pb-3 pr-4">Subtes & Soal</th>
                                        <th className="pb-3 pr-4">Peserta</th>
                                        <th className="pb-3 text-right">Aksi Cepat</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-slate-100 dark:divide-neutral-800">
                                    {admin_tryouts.map((item) => (
                                        <tr key={item.id} className="group">
                                            <td className="py-3.5 pr-4 font-mono text-xs font-bold text-[#2563EB]">
                                                {item.code}
                                            </td>
                                            <td className="py-3.5 pr-4 font-semibold text-slate-900 dark:text-white">
                                                {item.title}
                                            </td>
                                            <td className="py-3.5 pr-4">
                                                <Badge
                                                    variant={
                                                        item.is_active
                                                            ? 'default'
                                                            : 'secondary'
                                                    }
                                                    className={
                                                        item.is_active
                                                            ? 'bg-emerald-50 text-emerald-700 hover:bg-emerald-50 dark:bg-emerald-950/60 dark:text-emerald-300'
                                                            : ''
                                                    }
                                                >
                                                    {item.is_active ? 'Aktif' : 'Draft'}
                                                </Badge>
                                            </td>
                                            <td className="py-3.5 pr-4 text-xs text-slate-600 dark:text-slate-400">
                                                {item.subtests_count} Subtes •{' '}
                                                <span className="font-semibold text-slate-900 dark:text-white">
                                                    {item.questions_count} Soal
                                                </span>
                                            </td>
                                            <td className="py-3.5 pr-4 text-xs text-slate-600 dark:text-slate-400">
                                                {item.sessions_count} sesi
                                            </td>
                                            <td className="py-3.5 text-right">
                                                <div className="flex items-center justify-end gap-2">
                                                    <Button
                                                        asChild
                                                        size="sm"
                                                        className="h-8 rounded-lg bg-[#2563EB] text-xs text-white hover:bg-[#1D4ED8]"
                                                    >
                                                        <Link
                                                            href={adminSubtestsIndex(
                                                                item.id,
                                                            )}
                                                        >
                                                            Kelola 7 Subtes & Soal
                                                        </Link>
                                                    </Button>
                                                    <Button
                                                        asChild
                                                        size="sm"
                                                        variant="outline"
                                                        className="h-8 rounded-lg text-xs"
                                                    >
                                                        <Link
                                                            href={adminTryoutsEdit(
                                                                item.id,
                                                            )}
                                                        >
                                                            Edit
                                                        </Link>
                                                    </Button>
                                                </div>
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    </div>
                )}

                <div className="grid flex-1 gap-6 lg:grid-cols-3">
                    <div className="space-y-4 lg:col-span-2">
                        <div className="flex items-center justify-between">
                            <div>
                                <h2 className="text-lg font-bold text-slate-900 dark:text-white">
                                    Paket Try Out UTBK-SNBT Tersedia
                                </h2>
                                
                            </div>
                            <Link
                                href={tryoutIndex()}
                                className="text-xs font-semibold text-[#2563EB] hover:underline"
                            >
                                Lihat Semua →
                            </Link>
                        </div>

                        <div className="grid gap-4">
                            {tryouts.map((tryout) => {
                                const session = tryout.existing_session;
                                const isCompleted =
                                    session?.status === 'completed' ||
                                    session?.status === 'expired';
                                const isInProgress =
                                    session?.status === 'in_progress' ||
                                    session?.status === 'subtest_break';

                                return (
                                    <div
                                        key={tryout.id}
                                        className="flex flex-col justify-between gap-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs transition-all hover:border-blue-200 hover:shadow-sm sm:flex-row sm:items-center dark:border-neutral-800 dark:bg-neutral-900"
                                    >
                                        <div className="space-y-2">
                                            <div className="flex flex-wrap items-center gap-2">
                                                
                                                
                                                {isCompleted && (
                                                    <span className="inline-flex items-center gap-1 rounded-md bg-emerald-50 px-2 py-0.5 text-xs font-semibold text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300">
                                                        <CheckCircle2 className="size-3.5" />
                                                        Selesai
                                                    </span>
                                                )}
                                            </div>
                                            <h3 className="text-base font-bold text-slate-900 dark:text-white">
                                                {tryout.title}
                                            </h3>
                                            {tryout.description && (
                                                <p className="line-clamp-2 text-xs text-slate-600 dark:text-slate-400">
                                                    {tryout.description}
                                                </p>
                                            )}
                                            <div className="flex flex-wrap items-center gap-4 pt-1 text-xs text-slate-500">
                                                <span className="inline-flex items-center gap-1.5">
                                                    <Clock className="size-3.5 text-[#2563EB]" />
                                                    {tryout.duration_minutes} Menit
                                                </span>
                                                <span className="inline-flex items-center gap-1.5">
                                                    <FileQuestion className="size-3.5 text-[#2563EB]" />
                                                    {tryout.actual_questions_count > 0
                                                        ? `${tryout.actual_questions_count} Soal Aktif`
                                                        : `${tryout.questions_count} Target Soal`}
                                                </span>
                                            </div>
                                        </div>

                                        <div className="flex shrink-0 flex-col gap-2 sm:items-end">
                                            {isCompleted && session ? (
                                                <div className="flex flex-wrap gap-2">
                                                    <Button
                                                        asChild
                                                        size="sm"
                                                        variant="outline"
                                                        className="rounded-xl text-xs"
                                                    >
                                                        <Link
                                                            href={tryoutEvaluation(
                                                                session.token,
                                                            )}
                                                        >
                                                            Pembahasan
                                                        </Link>
                                                    </Button>
                                                    <Button
                                                        asChild
                                                        size="sm"
                                                        className="rounded-xl bg-[#2563EB] text-xs text-white hover:bg-[#1D4ED8]"
                                                    >
                                                        <Link
                                                            href={tryoutResult(
                                                                session.token,
                                                            )}
                                                        >
                                                            Hasil & Skor IRT
                                                        </Link>
                                                    </Button>
                                                </div>
                                            ) : isInProgress && session ? (
                                                <Button
                                                    asChild
                                                    size="sm"
                                                    className="rounded-xl bg-amber-600 text-xs text-white hover:bg-amber-700"
                                                >
                                                    <Link
                                                        href={tryoutExam(
                                                            session.token,
                                                        )}
                                                    >
                                                        <PlayCircle className="mr-1.5 size-4" />
                                                        Lanjutkan Ujian
                                                    </Link>
                                                </Button>
                                            ) : (
                                                <Button
                                                    asChild
                                                    size="sm"
                                                    className="rounded-xl bg-[#2563EB] text-xs text-white hover:bg-[#1D4ED8]"
                                                >
                                                    <Link
                                                        href={tryoutShow(
                                                            tryout.code,
                                                        )}
                                                    >
                                                        Mulai Try Out
                                                        <ArrowRight className="ml-1.5 size-3.5" />
                                                    </Link>
                                                </Button>
                                            )}
                                        </div>
                                    </div>
                                );
                            })}
                        </div>
                    </div>

                    
                </div>
            </div>
        </>
    );
}

