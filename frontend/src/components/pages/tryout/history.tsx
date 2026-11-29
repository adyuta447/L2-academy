'use client';

import Link from 'next/link';
import { ArrowLeft, BookOpen } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { tryoutHistory, tryoutIndex, tryoutResult } from '@/routes';

interface SubtestScoreItem {
    subtest_id: number;
    subtest_type: string;
    short_label: string;
    title: string;
    scaled_score: number;
    correct_count: number;
    wrong_count: number;
    unanswered_count: number;
}

interface HistoryRecord {
    id: number;
    total_score: number;
    percentile: number;
    subtest_scores: SubtestScoreItem[];
    correct_count: number;
    wrong_count: number;
    unanswered_count: number;
    total_questions: number;
    accuracy: number;
    completed_at: string | null;
    tryout: {
        id: number;
        code: string;
        title: string;
    } | null;
    session: {
        token: string;
        subtest_order_mode: 'sequential' | 'random';
    } | null;
}

function formatDate(dateString: string | null): string {
    if (!dateString) return '-';
    try {
        const d = new Date(dateString);
        return d.toLocaleDateString('id-ID', {
            day: 'numeric',
            month: 'short',
            year: 'numeric',
        });
    } catch {
        return dateString;
    }
}

function HistoryScoreRing({
    score,
    max = 1000,
    size = 56,
    strokeWidth = 4.5,
}: {
    score: number;
    max?: number;
    size?: number;
    strokeWidth?: number;
}) {
    const radius = (size - strokeWidth) / 2;
    const circumference = 2 * Math.PI * radius;
    const normalized = Math.max(0, Math.min(1, score / max));
    const offset = circumference - normalized * circumference;

    return (
        <div
            className="relative inline-flex shrink-0 items-center justify-center"
            style={{ width: size, height: size }}
        >
            <svg
                className="-rotate-90 transform"
                width={size}
                height={size}
                viewBox={`0 0 ${size} ${size}`}
            >
                <circle
                    cx={size / 2}
                    cy={size / 2}
                    r={radius}
                    stroke="currentColor"
                    strokeWidth={strokeWidth}
                    fill="transparent"
                    className="text-sky-100 dark:text-neutral-800"
                />
                <circle
                    cx={size / 2}
                    cy={size / 2}
                    r={radius}
                    stroke="#0284C7"
                    strokeWidth={strokeWidth}
                    strokeDasharray={circumference}
                    strokeDashoffset={offset}
                    strokeLinecap="round"
                    fill="transparent"
                    className="transition-all duration-700 ease-out"
                />
            </svg>
            <span className="absolute font-mono text-xs font-bold text-[#0284C7] dark:text-sky-400 tabular-nums">
                {Math.round(score)}
            </span>
        </div>
    );
}

export default function TryoutHistoryPage({
    histories = [],
}: {
    histories: HistoryRecord[];
}) {
    return (
        <>

            <div className="min-h-screen bg-[#F8FAFC] pb-16 text-[#0F172A] antialiased dark:bg-neutral-950 dark:text-neutral-100">
                <div className="mx-auto max-w-2xl px-4 py-6 sm:px-6">
                    <div className="mb-6 flex items-center gap-3">
                        <Link
                            href={tryoutIndex()}
                            className="flex size-9 items-center justify-center rounded-xl border border-slate-200 bg-white text-slate-600 transition hover:bg-slate-50 hover:text-slate-900 dark:border-neutral-800 dark:bg-neutral-900 dark:text-neutral-400 dark:hover:bg-neutral-800 dark:hover:text-white"
                            title="Kembali ke Katalog Try Out"
                        >
                            <ArrowLeft className="size-4" />
                        </Link>
                        <div>
                            <h1 className="text-xl font-bold tracking-tight text-slate-900 sm:text-2xl dark:text-white">
                                Riwayat Try Out
                            </h1>
                            <p className="text-xs text-slate-500 dark:text-neutral-400">
                                Daftar try out yang telah kamu selesaikan.
                            </p>
                        </div>
                    </div>

                    {histories.length === 0 ? (
                        <div className="rounded-2xl border border-slate-200 bg-white p-12 text-center shadow-2xs dark:border-neutral-800 dark:bg-neutral-900">
                            <BookOpen className="mx-auto mb-3 size-9 text-slate-300 dark:text-neutral-600" />
                            <h2 className="text-base font-bold text-slate-900 dark:text-white">
                                Belum Ada Riwayat Try Out
                            </h2>
                            <p className="mx-auto mt-1 max-w-sm text-xs text-slate-500 dark:text-neutral-400">
                                Kamu belum menyelesaikan paket try out. Mulai pengerjaan untuk melihat riwayat dan skor IRT kamu.
                            </p>
                            <Button
                                asChild
                                className="mt-5 h-9 rounded-xl bg-[#2563EB] px-4 text-xs font-semibold text-white shadow-2xs hover:bg-[#1D4ED8]"
                            >
                                <Link href={tryoutIndex()}>Pilih Paket Try Out</Link>
                            </Button>
                        </div>
                    ) : (
                        <div className="space-y-3.5">
                            {histories.map((item) => (
                                <div
                                    key={item.id}
                                    className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-2xs transition hover:border-slate-300 dark:border-neutral-800 dark:bg-neutral-900 dark:hover:border-neutral-700"
                                >
                                    <div className="flex items-center justify-between p-4.5 sm:p-5">
                                        <div className="min-w-0 pr-4">
                                            <h2 className="truncate text-sm font-bold tracking-tight text-slate-900 sm:text-base dark:text-white">
                                                {item.tryout?.title ??
                                                    'Tryout UTBK-SNBT'}
                                            </h2>
                                            <p className="mt-1 text-xs font-medium text-slate-400 dark:text-neutral-400">
                                                {formatDate(item.completed_at)}
                                            </p>
                                        </div>

                                        <HistoryScoreRing
                                            score={item.total_score}
                                        />
                                    </div>

                                    <div className="border-t border-slate-100 px-4.5 py-3 sm:px-5 dark:border-neutral-800">
                                        {item.session?.token ? (
                                            <Link
                                                href={tryoutResult(
                                                    item.session.token,
                                                )}
                                                className="inline-block text-xs font-bold text-[#0284C7] transition hover:text-[#0369A1] sm:text-sm dark:text-sky-400 dark:hover:text-sky-300"
                                            >
                                                Lihat Hasil
                                            </Link>
                                        ) : (
                                            <span className="text-xs text-slate-400">
                                                Hasil tidak tersedia
                                            </span>
                                        )}
                                    </div>
                                </div>
                            ))}
                        </div>
                    )}
                </div>
            </div>
        </>
    );
}

