'use client';

import Link from 'next/link';
import { ArrowLeft, Award, BookOpen, Check, Clock, Download, Info, Minus, Target, X } from 'lucide-react';
import { useState } from 'react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/button';
import { api } from '@/lib/api/endpoints';
import { download } from '@/lib/api/download';
import { cn } from '@/lib/utils';
import { tryoutEvaluation, tryoutHistory, tryoutIndex } from '@/routes';

interface SectionResult {
    id: number;
    kind: string;
    title: string;
    correct: number;
    wrong: number;
    unanswered: number;
    total_questions: number;
    scaled_score: number;
    min: number;
    max: number;
    cefr: string;
    time_spent_seconds: number;
}

interface BreakdownRow {
    section: string;
    group: 'part' | 'question_type';
    key: string;
    label: string;
    correct: number;
    total: number;
    accuracy: number;
}

interface SectionOutcome {
    section_id: number;
    kind: string;
    outcome: 'submitted' | 'time_up' | 'anti_cheat';
    ended_at: string;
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
        finish_reason: string;
        started_at: string | null;
        completed_at: string | null;
        total_time_seconds: number;
    };
    export_eligible: boolean;
    section_outcomes: SectionOutcome[];
    score: { total: number; min: number; max: number; cefr: string; is_estimate: boolean };
    sections: SectionResult[];
    breakdown: BreakdownRow[];
    disclaimer: string;
}

const outcomeLabel: Record<SectionOutcome['outcome'], string> = {
    submitted: 'Dikirim',
    time_up: 'Waktu habis',
    anti_cheat: 'Dihentikan pengawas sistem',
};

function formatDuration(totalSeconds: number): string {
    const hours = Math.floor(totalSeconds / 3600);
    const minutes = Math.floor((totalSeconds % 3600) / 60);
    const seconds = totalSeconds % 60;
    if (hours > 0) {
        return `${hours}j ${minutes}m ${seconds}s`;
    }
    return `${minutes}m ${seconds}s`;
}

export default function TryoutResultPage({ tryout, session, export_eligible, section_outcomes = [], score, sections = [], breakdown = [], disclaimer }: ResultProps) {
    const [downloading, setDownloading] = useState<string | null>(null);

    const correct = sections.reduce((sum, s) => sum + s.correct, 0);
    const wrong = sections.reduce((sum, s) => sum + s.wrong, 0);
    const unanswered = sections.reduce((sum, s) => sum + s.unanswered, 0);
    const total = correct + wrong + unanswered;
    const ratio = (n: number) => (total > 0 ? (n / total) * 100 : 0);
    const accuracy = total > 0 ? Math.round((correct / total) * 100) : 0;
    const scoreProgress = score.max > score.min ? Math.min(100, Math.max(0, ((score.total - score.min) / (score.max - score.min)) * 100)) : 0;
    const outcomeOf = (sectionId: number) => section_outcomes.find((o) => o.section_id === sectionId)?.outcome;

    const exportPdf = async (mode: 'questions_explanations' | 'all_with_user_answers') => {
        setDownloading(mode);
        const error = await download(api.exams.export(session.token, mode), `tryout-${mode}.pdf`);
        setDownloading(null);
        if (error) {
            toast.error(error);
        }
    };

    return (
        <>
            <title>{`Laporan Hasil & Skor • ${tryout.title} | L2 Academy`}</title>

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
                                        Simulasi TOEFL ITP
                                    </span>
                                    <span className="text-xs text-slate-400">•</span>
                                    <span className="text-xs font-medium text-slate-500 dark:text-neutral-400">Evaluasi Selesai</span>
                                </div>
                                <h1 className="mt-0.5 truncate text-lg font-bold tracking-tight text-slate-900 sm:text-xl dark:text-white">{tryout.title}</h1>
                            </div>
                        </div>

                        <div className="flex flex-wrap items-center gap-2.5">
                            <Button asChild variant="outline" className="h-9 rounded-lg border-slate-200 bg-white px-3.5 text-xs font-semibold text-slate-700 shadow-2xs hover:bg-slate-50 dark:border-neutral-800 dark:bg-neutral-900 dark:text-neutral-200 dark:hover:bg-neutral-800">
                                <Link href={tryoutHistory()}>
                                    <Award className="mr-1.5 size-3.5 text-slate-500" />
                                    Riwayat
                                </Link>
                            </Button>
                            <Button asChild className="h-9 rounded-lg bg-[#2563EB] px-4 text-xs font-semibold text-white shadow-2xs hover:bg-[#1D4ED8]">
                                <Link href={tryoutEvaluation(session.token)}>
                                    <BookOpen className="mr-1.5 size-3.5" />
                                    Buka Pembahasan
                                </Link>
                            </Button>
                        </div>
                    </div>
                </div>

                <div className="mx-auto max-w-7xl space-y-6 px-4 py-6 sm:px-6">
                    <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-2xs dark:border-neutral-800 dark:bg-neutral-900">
                        <div className="grid grid-cols-1 divide-y divide-slate-100 md:grid-cols-12 md:divide-x md:divide-y-0 dark:divide-neutral-800">
                            <div className="p-5 sm:p-6 md:col-span-4">
                                <div className="flex items-center justify-between">
                                    <span className="text-xs font-semibold tracking-wider text-slate-500 uppercase dark:text-neutral-400">Skor Total</span>
                                    <span className="rounded bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] font-bold text-slate-600 dark:bg-neutral-800 dark:text-neutral-300">
                                        Skala {score.min}–{score.max}
                                    </span>
                                </div>
                                <div className="mt-3 flex items-baseline gap-2">
                                    <span className="font-mono text-4xl font-extrabold tracking-tight text-slate-900 tabular-nums sm:text-5xl dark:text-white">{score.total}</span>
                                    <span className="font-mono text-sm font-semibold text-slate-400 dark:text-neutral-500">/ {score.max}</span>
                                </div>
                                <div className="mt-4 h-2 w-full overflow-hidden rounded-full bg-slate-100 dark:bg-neutral-800">
                                    <div className="h-full rounded-full bg-[#2563EB] transition-all duration-700 ease-out" style={{ width: `${scoreProgress}%` }} />
                                </div>
                                <div className="mt-4 flex items-center gap-2">
                                    <span className="inline-flex items-center rounded-md bg-emerald-50 px-2 py-1 text-xs font-semibold text-emerald-700 dark:bg-emerald-950/50 dark:text-emerald-300">
                                        <Target className="mr-1 size-3" />
                                        Level CEFR {score.cefr}
                                    </span>
                                    {score.is_estimate && <span className="text-xs text-slate-500 dark:text-neutral-400">Estimasi</span>}
                                </div>
                            </div>

                            <div className="p-5 sm:p-6 md:col-span-4">
                                <div className="flex items-center justify-between">
                                    <span className="text-xs font-semibold tracking-wider text-slate-500 uppercase dark:text-neutral-400">Komposisi Jawaban</span>
                                    <span className="font-mono text-xs font-bold text-slate-600 dark:text-neutral-300">{total} Soal</span>
                                </div>
                                <div className="mt-3 flex items-baseline gap-2">
                                    <span className="font-mono text-4xl font-extrabold tracking-tight text-slate-900 tabular-nums sm:text-5xl dark:text-white">{accuracy}%</span>
                                    <span className="text-xs font-medium text-slate-500 dark:text-neutral-400">Tingkat Akurasi</span>
                                </div>
                                <div className="mt-4 flex h-2 w-full overflow-hidden rounded-full bg-slate-100 dark:bg-neutral-800">
                                    <div className="h-full bg-emerald-500" style={{ width: `${ratio(correct)}%` }} title={`Benar: ${correct} soal`} />
                                    <div className="h-full bg-rose-500" style={{ width: `${ratio(wrong)}%` }} title={`Salah: ${wrong} soal`} />
                                    <div className="h-full bg-slate-300" style={{ width: `${ratio(unanswered)}%` }} title={`Kosong: ${unanswered} soal`} />
                                </div>
                                <div className="mt-3.5 grid grid-cols-3 gap-2 text-center">
                                    <div>
                                        <div className="font-mono text-lg font-bold text-emerald-600">{correct}</div>
                                        <div className="text-[10px] font-medium text-emerald-600">Benar</div>
                                    </div>
                                    <div>
                                        <div className="font-mono text-lg font-bold text-rose-600">{wrong}</div>
                                        <div className="text-[10px] font-medium text-rose-600">Salah</div>
                                    </div>
                                    <div>
                                        <div className="font-mono text-lg font-bold text-slate-600">{unanswered}</div>
                                        <div className="text-[10px] font-medium text-slate-500">Kosong</div>
                                    </div>
                                </div>
                            </div>

                            <div className="p-5 sm:p-6 md:col-span-4">
                                <span className="text-xs font-semibold tracking-wider text-slate-500 uppercase dark:text-neutral-400">Waktu Pengerjaan</span>
                                <div className="mt-3 flex items-center gap-2">
                                    <Clock className="size-5 text-[#2563EB]" />
                                    <span className="font-mono text-2xl font-extrabold text-slate-900 dark:text-white">{formatDuration(session.total_time_seconds)}</span>
                                </div>
                                {session.finish_reason === 'anti_cheat' && <p className="mt-3 text-xs text-rose-600">Ujian dikumpulkan otomatis karena pelanggaran pengawas sistem.</p>}
                                <div className="mt-4 space-y-1.5 border-t border-slate-100 pt-3 dark:border-neutral-800">
                                    {sections.map((s) => {
                                        const outcome = outcomeOf(s.id);
                                        return (
                                            <div key={s.id} className="flex items-center justify-between text-xs">
                                                <span className="text-slate-600 dark:text-neutral-300">{s.title}</span>
                                                <span className={cn('font-semibold', outcome === 'submitted' ? 'text-emerald-600' : outcome ? 'text-amber-600' : 'text-slate-400')}>{outcome ? outcomeLabel[outcome] : 'Tidak dibuka'}</span>
                                            </div>
                                        );
                                    })}
                                </div>
                            </div>
                        </div>
                    </div>

                    <div className="grid gap-4 md:grid-cols-3">
                        {sections.map((s) => (
                            <div key={s.id} className="rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs dark:border-neutral-800 dark:bg-neutral-900">
                                <div className="flex items-start justify-between gap-2">
                                    <h3 className="text-sm font-bold text-slate-900 dark:text-white">{s.title}</h3>
                                    <span className="rounded bg-blue-50 px-1.5 py-0.5 font-mono text-[10px] font-bold text-blue-700">{s.cefr}</span>
                                </div>
                                <div className="mt-3 flex items-baseline gap-2">
                                    <span className="font-mono text-3xl font-extrabold text-slate-900 tabular-nums dark:text-white">{s.scaled_score}</span>
                                    <span className="font-mono text-xs text-slate-400">
                                        / {s.max} (min {s.min})
                                    </span>
                                </div>
                                <div className="mt-3 grid grid-cols-3 gap-1.5 text-center text-[11px] font-semibold">
                                    <div className="rounded-lg bg-emerald-50 py-1.5 text-emerald-700">
                                        <Check className="mx-auto mb-0.5 size-3" />
                                        {s.correct} Benar
                                    </div>
                                    <div className="rounded-lg bg-rose-50 py-1.5 text-rose-700">
                                        <X className="mx-auto mb-0.5 size-3" />
                                        {s.wrong} Salah
                                    </div>
                                    <div className="rounded-lg bg-slate-100 py-1.5 text-slate-600">
                                        <Minus className="mx-auto mb-0.5 size-3" />
                                        {s.unanswered} Kosong
                                    </div>
                                </div>
                                <p className="mt-2.5 text-[11px] text-slate-500">
                                    {s.total_questions} soal • {formatDuration(s.time_spent_seconds)}
                                </p>
                            </div>
                        ))}
                    </div>

                    {breakdown.length > 0 && (
                        <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs sm:p-6 dark:border-neutral-800 dark:bg-neutral-900">
                            <h2 className="text-base font-bold tracking-tight text-slate-900 sm:text-lg dark:text-white">Rincian per Bagian Soal</h2>
                            <div className="mt-4 overflow-x-auto">
                                <table className="w-full text-left text-sm">
                                    <thead>
                                        <tr className="border-b border-slate-100 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-neutral-800">
                                            <th className="pb-3 pr-4">Bagian</th>
                                            <th className="pb-3 pr-4">Topik</th>
                                            <th className="pb-3 pr-4 text-center">Benar</th>
                                            <th className="pb-3 text-right">Akurasi</th>
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-slate-100 dark:divide-neutral-800">
                                        {breakdown.map((row) => (
                                            <tr key={`${row.section}-${row.group}-${row.key}`}>
                                                <td className="py-3 pr-4 text-xs capitalize text-slate-500">{row.section.replaceAll('_', ' ')}</td>
                                                <td className="py-3 pr-4 font-semibold text-slate-900 dark:text-white">{row.label}</td>
                                                <td className="py-3 pr-4 text-center font-mono text-xs text-slate-700 dark:text-neutral-300">
                                                    {row.correct}/{row.total}
                                                </td>
                                                <td className="py-3 text-right font-mono text-xs font-bold text-slate-900 dark:text-white">{Math.round(row.accuracy)}%</td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        </div>
                    )}

                    <div className="flex flex-col gap-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs sm:flex-row sm:items-center sm:justify-between sm:p-6 dark:border-neutral-800 dark:bg-neutral-900">
                        <div className="flex items-start gap-3 text-xs leading-relaxed text-slate-600 dark:text-neutral-400">
                            <Info className="mt-0.5 size-4 shrink-0 text-[#2563EB]" />
                            <p>{disclaimer}</p>
                        </div>
                        <div className="flex shrink-0 flex-col items-start gap-2">
                            <div className="flex flex-wrap gap-2">
                                <Button type="button" variant="outline" disabled={!export_eligible || downloading !== null} onClick={() => void exportPdf('questions_explanations')} className="h-9 rounded-lg text-xs font-semibold">
                                    <Download className="mr-1.5 size-3.5" />
                                    PDF Soal & Pembahasan
                                </Button>
                                <Button type="button" variant="outline" disabled={!export_eligible || downloading !== null} onClick={() => void exportPdf('all_with_user_answers')} className="h-9 rounded-lg text-xs font-semibold">
                                    <Download className="mr-1.5 size-3.5" />
                                    PDF + Jawaban Saya
                                </Button>
                            </div>
                            {!export_eligible && <p className="text-[11px] text-slate-500">PDF hanya tersedia jika ketiga bagian dikirim dan tidak ada soal kosong.</p>}
                        </div>
                    </div>
                </div>
            </div>
        </>
    );
}
