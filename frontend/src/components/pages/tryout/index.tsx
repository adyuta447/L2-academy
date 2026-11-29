'use client';

import Link from 'next/link';
import { ChevronDown, Search, X } from 'lucide-react';
import { useMemo, useState } from 'react';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';
import { tryoutEvaluation, tryoutExam, tryoutHistory, tryoutIndex, tryoutResult, tryoutShow } from '@/routes';

interface BackendTryout {
    id: number;
    code: string;
    title: string;
    description: string | null;
    start_at: string | null;
    end_at: string | null;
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

interface TryoutCatalogProps {
    tryouts?: BackendTryout[];
}

function formatDateRange(
    startAt: string | null,
    endAt: string | null,
): string | null {
    if (!startAt && !endAt) {
        return null;
    }

    const months = [
        'Jan',
        'Feb',
        'Mar',
        'Apr',
        'Mei',
        'Jun',
        'Jul',
        'Agu',
        'Sep',
        'Okt',
        'Nov',
        'Des',
    ];

    if (startAt && endAt) {
        const s = new Date(startAt);
        const e = new Date(endAt);
        const sDay = s.getDate();
        const sMonth = months[s.getMonth()];
        const eDay = e.getDate();
        const eMonth = months[e.getMonth()];
        const sYear = s.getFullYear();
        const eYear = e.getFullYear();

        if (sYear === eYear && sMonth === eMonth) {
            return `${sDay} – ${eDay} ${sMonth} ${sYear}`;
        }
        if (sYear === eYear) {
            return `${sDay} ${sMonth} – ${eDay} ${eMonth} ${sYear}`;
        }
        return `${sDay} ${sMonth} ${sYear} – ${eDay} ${eMonth} ${eYear}`;
    }

    if (startAt) {
        const s = new Date(startAt);
        return `Mulai ${s.getDate()} ${months[s.getMonth()]} ${s.getFullYear()}`;
    }

    if (endAt) {
        const e = new Date(endAt);
        return `Hingga ${e.getDate()} ${months[e.getMonth()]} ${e.getFullYear()}`;
    }

    return null;
}

function getBadgeNumber(title: string, code: string, index: number): string {
    const titleMatch =
        title.match(/(?:SNBT|Try Out|UTBK|Ke-)\s*(\d+)/i) ||
        title.match(/(\d+)/);
    if (titleMatch) {
        return titleMatch[1].padStart(2, '0');
    }
    const codeMatch = code.match(/(\d+)(?:$|[^\d])/);
    if (codeMatch) {
        return codeMatch[1].slice(-2).padStart(2, '0');
    }
    return String(index + 1).padStart(2, '0');
}

export default function TryoutCatalog({
    tryouts = [],
}: TryoutCatalogProps) {
    const [searchQuery, setSearchQuery] = useState('');
    const [sortOption, setSortOption] = useState<'terbaru' | 'terlama'>(
        'terbaru',
    );
    const [isSortOpen, setIsSortOpen] = useState(false);

    const myTryouts = useMemo(() => {
        return tryouts.filter((t) => t.existing_session !== null);
    }, [tryouts]);

    const filteredTryouts = useMemo(() => {
        let list = [...tryouts];

        if (searchQuery.trim()) {
            const q = searchQuery.toLowerCase().trim();
            list = list.filter(
                (item) =>
                    item.title.toLowerCase().includes(q) ||
                    item.code.toLowerCase().includes(q) ||
                    (item.description &&
                        item.description.toLowerCase().includes(q)),
            );
        }

        if (sortOption === 'terlama') {
            list.sort((a, b) => {
                const dateA = a.start_at ? new Date(a.start_at).getTime() : 0;
                const dateB = b.start_at ? new Date(b.start_at).getTime() : 0;
                return dateA - dateB;
            });
        } else {
            list.sort((a, b) => {
                const dateA = a.start_at ? new Date(a.start_at).getTime() : 0;
                const dateB = b.start_at ? new Date(b.start_at).getTime() : 0;
                return dateB - dateA;
            });
        }

        return list;
    }, [tryouts, searchQuery, sortOption]);

    return (
        <>

            <div className="min-h-screen bg-[#F8FAFC] p-4 pb-20 md:p-6 lg:p-8 dark:bg-neutral-950">
                <div className="mx-auto max-w-5xl space-y-8">
                    <div>
                        <h1 className="text-2xl font-extrabold tracking-tight text-slate-900 sm:text-3xl dark:text-white">
                            Try Out
                        </h1>
                        <p className="mt-1 text-xs text-slate-500 sm:text-sm dark:text-slate-400">
                            Kerjakan simulasi, lihat peringkat, dan ukur kesiapanmu.
                        </p>
                    </div>

                    {myTryouts.length > 0 && (
                        <section className="space-y-3">
                            <div className="flex items-center justify-between">
                                <div className="flex items-center gap-2">
                                    <h2 className="text-xs font-bold tracking-wider text-slate-500 uppercase dark:text-slate-400">
                                        TRY OUT SAYA
                                    </h2>
                                    <span className="inline-flex items-center justify-center rounded-md bg-blue-50 px-2 py-0.5 text-xs font-bold text-[#2563EB] dark:bg-blue-950/60 dark:text-blue-400">
                                        {myTryouts.length}
                                    </span>
                                </div>
                                <Link
                                    href={tryoutHistory()}
                                    className="text-xs font-semibold text-[#2563EB] transition hover:underline dark:text-blue-400"
                                >
                                    Riwayat & Skor IRT &rarr;
                                </Link>
                            </div>

                            <div className="space-y-3">
                                {myTryouts.map((tryout, index) => {
                                    const session = tryout.existing_session!;
                                    const isCompleted =
                                        session.status === 'completed' ||
                                        session.status === 'expired';
                                    const isInProgress =
                                        session.status === 'in_progress' ||
                                        session.status === 'subtest_break';
                                    const badgeNum = getBadgeNumber(
                                        tryout.title,
                                        tryout.code,
                                        index,
                                    );
                                    const dateStr = formatDateRange(
                                        tryout.start_at,
                                        tryout.end_at,
                                    );

                                    return (
                                        <div
                                            key={tryout.id}
                                            className="flex flex-col justify-between gap-4 rounded-2xl border border-slate-200 bg-white p-4 shadow-2xs transition hover:border-slate-300 sm:flex-row sm:items-center sm:p-5 dark:border-neutral-800 dark:bg-neutral-900"
                                        >
                                            <div className="flex min-w-0 flex-1 items-center gap-3.5">
                                                <div className="flex size-13 shrink-0 flex-col items-center justify-center rounded-xl bg-[#2563EB] text-white shadow-2xs sm:size-14">
                                                    <span className="text-[9px] font-bold tracking-wider text-blue-100 uppercase">
                                                        SNBT
                                                    </span>
                                                    <span className="text-xl font-black tracking-tight leading-none sm:text-2xl">
                                                        {badgeNum}
                                                    </span>
                                                </div>

                                                <div className="min-w-0 flex-1">
                                                    <div className="mb-0.5 flex items-center gap-2 text-xs">
                                                        {isCompleted ? (
                                                            <span className="inline-flex items-center gap-1 font-semibold text-emerald-600 dark:text-emerald-400">
                                                                <span className="size-1.5 rounded-full bg-emerald-500" />
                                                                Selesai
                                                            </span>
                                                        ) : isInProgress ? (
                                                            <span className="inline-flex items-center gap-1 font-semibold text-amber-600 dark:text-amber-400">
                                                                <span className="size-1.5 rounded-full bg-amber-500 animate-pulse" />
                                                                Sedang Berlangsung
                                                            </span>
                                                        ) : null}
                                                    </div>

                                                    <h3 className="truncate text-sm font-bold text-slate-900 sm:text-base dark:text-white">
                                                        {tryout.title}
                                                    </h3>
                                                    <p className="mt-0.5 truncate text-xs text-slate-500 dark:text-slate-400">
                                                        {dateStr
                                                            ? `${dateStr} · `
                                                            : ''}
                                                        {tryout.subtests_count}{' '}
                                                        Subtes ·{' '}
                                                        {tryout.duration_minutes}{' '}
                                                        Menit
                                                    </p>
                                                </div>
                                            </div>

                                            <div className="flex shrink-0 items-center gap-2">
                                                {isCompleted ? (
                                                    <>
                                                        <Button
                                                            asChild
                                                            variant="outline"
                                                            className="rounded-xl border-slate-200 text-xs font-semibold"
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
                                                            className="rounded-xl bg-[#2563EB] text-xs font-bold text-white shadow-xs hover:bg-blue-700"
                                                        >
                                                            <Link
                                                                href={tryoutResult(
                                                                    session.token,
                                                                )}
                                                            >
                                                                Lihat Skor IRT
                                                            </Link>
                                                        </Button>
                                                    </>
                                                ) : (
                                                    <Button
                                                        asChild
                                                        className="rounded-xl bg-[#2563EB] px-5 text-xs font-bold text-white shadow-xs hover:bg-blue-700"
                                                    >
                                                        <Link
                                                            href={tryoutExam(
                                                                session.token,
                                                            )}
                                                        >
                                                            Lanjutkan
                                                        </Link>
                                                    </Button>
                                                )}
                                            </div>
                                        </div>
                                    );
                                })}
                            </div>
                        </section>
                    )}

                    <section className="space-y-4">
                        <div className="flex flex-wrap items-center justify-between gap-3">
                            <div>
                                <div className="flex items-center gap-2">
                                    <h2 className="text-xs font-bold tracking-wider text-slate-500 uppercase dark:text-slate-400">
                                        TRY OUT TERSEDIA
                                    </h2>
                                    <span className="inline-flex items-center justify-center rounded-md bg-slate-100 px-2 py-0.5 text-xs font-bold text-slate-700 dark:bg-neutral-800 dark:text-slate-300">
                                        {filteredTryouts.length}
                                    </span>
                                </div>
                                
                            </div>
                        </div>

                        <div className="flex items-center gap-2.5">
                            <div className="relative min-w-0 flex-1">
                                <Search className="pointer-events-none absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-slate-400" />
                                <input
                                    type="text"
                                    value={searchQuery}
                                    onChange={(e) =>
                                        setSearchQuery(e.target.value)
                                    }
                                    placeholder="Cari nama atau kode paket try out..."
                                    className="h-10 w-full rounded-full border border-slate-200 bg-white pr-9 pl-10 text-xs text-slate-900 placeholder:text-slate-400 focus:border-[#2563EB] focus:ring-2 focus:ring-blue-500/20 focus:outline-hidden dark:border-neutral-800 dark:bg-neutral-900 dark:text-white"
                                />
                                {searchQuery && (
                                    <button
                                        type="button"
                                        onClick={() => setSearchQuery('')}
                                        className="absolute top-1/2 right-3 -translate-y-1/2 text-slate-400 hover:text-slate-600 dark:hover:text-white"
                                    >
                                        <X className="size-3.5" />
                                    </button>
                                )}
                            </div>

                            <div className="relative shrink-0">
                                <button
                                    type="button"
                                    onClick={() =>
                                        setIsSortOpen((prev) => !prev)
                                    }
                                    className="flex h-10 items-center gap-1.5 rounded-full border border-slate-200 bg-white px-4 text-xs font-medium text-slate-700 transition hover:bg-slate-50 dark:border-neutral-800 dark:bg-neutral-900 dark:text-slate-300 dark:hover:bg-neutral-800"
                                >
                                    <span>
                                        {sortOption === 'terbaru'
                                            ? 'Terbaru'
                                            : 'Terlama'}
                                    </span>
                                    <ChevronDown className="size-3.5 text-slate-400" />
                                </button>

                                {isSortOpen && (
                                    <div className="absolute right-0 z-30 mt-1.5 w-36 rounded-2xl border border-slate-200 bg-white p-1.5 shadow-xl dark:border-neutral-800 dark:bg-neutral-900">
                                        <button
                                            type="button"
                                            onClick={() => {
                                                setSortOption('terbaru');
                                                setIsSortOpen(false);
                                            }}
                                            className={cn(
                                                'w-full rounded-xl px-3 py-2 text-left text-xs font-medium transition',
                                                sortOption === 'terbaru'
                                                    ? 'bg-blue-50 font-bold text-[#2563EB] dark:bg-blue-950/40 dark:text-blue-300'
                                                    : 'text-slate-700 hover:bg-slate-50 dark:text-slate-300 dark:hover:bg-neutral-800',
                                            )}
                                        >
                                            Terbaru
                                        </button>
                                        <button
                                            type="button"
                                            onClick={() => {
                                                setSortOption('terlama');
                                                setIsSortOpen(false);
                                            }}
                                            className={cn(
                                                'w-full rounded-xl px-3 py-2 text-left text-xs font-medium transition',
                                                sortOption === 'terlama'
                                                    ? 'bg-blue-50 font-bold text-[#2563EB] dark:bg-blue-950/40 dark:text-blue-300'
                                                    : 'text-slate-700 hover:bg-slate-50 dark:text-slate-300 dark:hover:bg-neutral-800',
                                            )}
                                        >
                                            Terlama
                                        </button>
                                    </div>
                                )}
                            </div>
                        </div>

                        <div className="space-y-3">
                            {filteredTryouts.length === 0 ? (
                                <div className="rounded-2xl border border-dashed border-slate-200 bg-white p-10 text-center dark:border-neutral-800 dark:bg-neutral-900">
                                    <p className="text-sm font-semibold text-slate-700 dark:text-slate-300">
                                        {searchQuery
                                            ? `Tidak ada try out yang sesuai dengan pencarian "${searchQuery}".`
                                            : 'Belum ada paket try out yang aktif di database.'}
                                    </p>
                                    <p className="mt-1 text-xs text-slate-500">
                                        Paket simulasi akan muncul otomatis saat
                                        admin mengaktifkannya.
                                    </p>
                                </div>
                            ) : (
                                filteredTryouts.map((tryout, index) => {
                                    const session = tryout.existing_session;
                                    const isCompleted =
                                        session?.status === 'completed' ||
                                        session?.status === 'expired';
                                    const isInProgress =
                                        session?.status === 'in_progress' ||
                                        session?.status === 'subtest_break';
                                    const badgeNum = getBadgeNumber(
                                        tryout.title,
                                        tryout.code,
                                        index,
                                    );
                                    const dateStr = formatDateRange(
                                        tryout.start_at,
                                        tryout.end_at,
                                    );

                                    return (
                                        <div
                                            key={tryout.id}
                                            className="group flex flex-col justify-between gap-4 rounded-2xl border border-slate-200/90 bg-white p-4 shadow-2xs transition hover:border-slate-300 sm:flex-row sm:items-center sm:p-5 dark:border-neutral-800 dark:bg-neutral-900"
                                        >
                                            <div className="flex min-w-0 flex-1 items-center gap-3.5">
                                                <div className="flex size-13 shrink-0 flex-col items-center justify-center rounded-xl bg-[#2563EB] text-white shadow-2xs sm:size-14">
                                                    <span className="text-[9px] font-bold tracking-wider text-blue-100 uppercase">
                                                        SNBT
                                                    </span>
                                                    <span className="text-xl font-black tracking-tight leading-none sm:text-2xl">
                                                        {badgeNum}
                                                    </span>
                                                </div>

                                                <div className="min-w-0 flex-1">
                                                    <div className="mb-0.5 flex items-center gap-1.5 text-xs">
                                                        {isCompleted ? (
                                                            <span className="inline-flex items-center gap-1 font-semibold text-emerald-600 dark:text-emerald-400">
                                                                <span className="size-1.5 rounded-full bg-emerald-500" />
                                                                Selesai{' '}
                                                                {session?.total_score !==
                                                                    null &&
                                                                    `• Skor IRT: ${session?.total_score?.toFixed(1)}`}
                                                            </span>
                                                        ) : isInProgress ? (
                                                            <span className="inline-flex items-center gap-1 font-semibold text-amber-600 dark:text-amber-400">
                                                                <span className="size-1.5 rounded-full bg-amber-500 animate-pulse" />
                                                                Sedang Berlangsung
                                                            </span>
                                                        ) : tryout.is_closed ? (
                                                            <span className="inline-flex items-center gap-1 text-slate-500 dark:text-slate-400">
                                                                <span className="size-1.5 rounded-full bg-slate-400" />
                                                                Berakhir
                                                            </span>
                                                        ) : tryout.is_upcoming ? (
                                                            <span className="inline-flex items-center gap-1 text-blue-600 dark:text-blue-400">
                                                                <span className="size-1.5 rounded-full bg-blue-500" />
                                                                Segera Hadir
                                                            </span>
                                                        ) : (
                                                            <span className="inline-flex items-center gap-1 font-medium text-emerald-600 dark:text-emerald-400">
                                                                <span className="size-1.5 rounded-full bg-emerald-500" />
                                                                Tersedia
                                                            </span>
                                                        )}
                                                        <span className="text-slate-300 dark:text-neutral-700">
                                                            •
                                                        </span>
                                                        <span className="font-mono text-[11px] text-slate-400">
                                                            {tryout.code}
                                                        </span>
                                                    </div>

                                                    <h3 className="truncate text-sm font-bold text-slate-900 transition group-hover:text-[#2563EB] sm:text-base dark:text-white dark:group-hover:text-blue-400">
                                                        {tryout.title}
                                                    </h3>

                                                    <p className="mt-0.5 truncate text-xs text-slate-500 dark:text-slate-400">
                                                        {dateStr
                                                            ? `${dateStr} · `
                                                            : ''}
                                                        {tryout.subtests_count}{' '}
                                                        Subtes ·{' '}
                                                        {
                                                            tryout.duration_minutes
                                                        }{' '}
                                                        Menit ·{' '}
                                                        {tryout.actual_questions_count >
                                                        0
                                                            ? tryout.actual_questions_count
                                                            : tryout.questions_count}{' '}
                                                        Soal
                                                    </p>
                                                </div>
                                            </div>

                                            <div className="flex shrink-0 items-center gap-2">
                                                {isCompleted && session ? (
                                                    <>
                                                        <Button
                                                            asChild
                                                            variant="outline"
                                                            className="rounded-xl border-slate-200 text-xs font-semibold"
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
                                                            className="rounded-xl bg-[#2563EB] text-xs font-bold text-white shadow-xs hover:bg-blue-700"
                                                        >
                                                            <Link
                                                                href={tryoutResult(
                                                                    session.token,
                                                                )}
                                                            >
                                                                Lihat Skor IRT
                                                            </Link>
                                                        </Button>
                                                    </>
                                                ) : isInProgress && session ? (
                                                    <Button
                                                        asChild
                                                        className="rounded-xl bg-amber-600 px-5 text-xs font-bold text-white shadow-xs hover:bg-amber-700"
                                                    >
                                                        <Link
                                                            href={tryoutExam(
                                                                session.token,
                                                            )}
                                                        >
                                                            Lanjutkan
                                                        </Link>
                                                    </Button>
                                                ) : (
                                                    <Button
                                                        asChild
                                                        className="rounded-xl bg-[#2563EB] px-5 text-xs font-bold text-white shadow-xs hover:bg-blue-700"
                                                    >
                                                        <Link
                                                            href={tryoutShow(
                                                                tryout.code,
                                                            )}
                                                        >
                                                            Mulai Try Out
                                                        </Link>
                                                    </Button>
                                                )}
                                            </div>
                                        </div>
                                    );
                                })
                            )}
                        </div>
                    </section>
                </div>
            </div>
        </>
    );
}

