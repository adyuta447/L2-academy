'use client';

import Link from 'next/link';
import { useForm } from '@/hooks/use-form';
import { ArrowLeft, Layers, Save } from 'lucide-react';
import type { FormEvent } from 'react';
import { Button } from '@/components/ui/button';
import { adminTryoutsIndex } from '@/routes';
import { api } from '@/lib/api/endpoints';

interface SectionBlueprint {
    kind: string;
    title: string;
    position: number;
    duration_minutes: number;
    question_count: number;
    parts: { key: string; label: string; question_count: number }[];
}

interface TryoutFormProps {
    mode: 'create' | 'edit';
    tryout: {
        id: number;
        code: string;
        title: string;
        description: string | null;
        start_at: string | null;
        end_at: string | null;
        is_active: boolean;
    } | null;
    default_sections: SectionBlueprint[];
}

// The API sends RFC3339; datetime-local inputs want "YYYY-MM-DDTHH:mm" (the API reads that in its own timezone).
const toInput = (iso: string | null | undefined, fallback: string) =>
    iso ? new Date(iso).toLocaleString('sv-SE', { hour12: false }).slice(0, 16).replace(' ', 'T') : fallback;

const inDays = (days: number) => toInput(new Date(Date.now() + days * 86400000).toISOString(), '');

export default function AdminTryoutForm({
    mode,
    tryout,
    default_sections = [],
}: TryoutFormProps) {

    const { data, setData, post, put, processing, errors } = useForm({
        code: tryout?.code ?? 'ITP-SIM-02',
        title: tryout?.title ?? '',
        description: tryout?.description ?? '',
        start_at: toInput(tryout?.start_at, inDays(0)),
        end_at: toInput(tryout?.end_at, inDays(30)),
        is_active: tryout?.is_active ?? false,
    });

    const handleSubmit = (e: FormEvent) => {
        e.preventDefault();
        if (mode === 'edit' && tryout) {
            put(api.admin.tryout(tryout.id));
        } else {
            post(api.admin.tryouts);
        }
    };

    return (
        <>
            <title>{mode === 'create'
                        ? 'Buat Paket Try Out Baru • Admin | L2 Academy'
                        : `Edit ${tryout?.title} • Admin | L2 Academy`}</title>
            <div className="flex flex-1 flex-col gap-6 bg-[#F8FAFC] p-4 md:p-6 dark:bg-neutral-950">
                <div>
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
                </div>

                <div className="grid gap-6 lg:grid-cols-12">
                    <form
                        onSubmit={handleSubmit}
                        className="space-y-5 rounded-2xl border border-slate-200 bg-white p-6 shadow-xs lg:col-span-7 dark:border-neutral-800 dark:bg-neutral-900"
                    >
                        <div>
                            <h1 className="text-xl font-extrabold text-slate-900 dark:text-white">
                                {mode === 'create'
                                    ? 'Buat Paket Try Out TOEFL ITP Baru'
                                    : 'Perbarui Paket Try Out TOEFL ITP'}
                            </h1>
                            <p className="mt-1 text-xs text-slate-500">
                                {mode === 'create'
                                    ? 'Sistem akan otomatis membuat tiga bagian tes setelah paket disimpan.'
                                    : 'Perbarui informasi dasar dan jadwal aktif paket simulasi ini.'}
                            </p>
                        </div>

                        <div className="grid gap-4 sm:grid-cols-3">
                            <div>
                                <label className="mb-1.5 block text-xs font-bold text-slate-700 uppercase dark:text-slate-300">
                                    Kode Paket (Unik)
                                </label>
                                <input
                                    type="text"
                                    maxLength={12}
                                    value={data.code}
                                    onChange={(e) =>
                                        setData(
                                            'code',
                                            e.target.value.toUpperCase(),
                                        )
                                    }
                                    className="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 font-mono text-sm font-bold uppercase focus:border-[#2563EB] focus:outline-none dark:border-neutral-700 dark:bg-neutral-800"
                                    required
                                />
                                {errors.code && (
                                    <p className="mt-1 text-xs text-rose-600">
                                        {errors.code}
                                    </p>
                                )}
                            </div>

                            <div className="sm:col-span-2">
                                <label className="mb-1.5 block text-xs font-bold text-slate-700 uppercase dark:text-slate-300">
                                    Judul Paket Try Out
                                </label>
                                <input
                                    type="text"
                                    value={data.title}
                                    onChange={(e) =>
                                        setData('title', e.target.value)
                                    }
                                    placeholder="Contoh: L2 ITP-Style Practice Test 2"
                                    className="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm font-medium focus:border-[#2563EB] focus:outline-none dark:border-neutral-700 dark:bg-neutral-800"
                                    required
                                />
                                {errors.title && (
                                    <p className="mt-1 text-xs text-rose-600">
                                        {errors.title}
                                    </p>
                                )}
                            </div>
                        </div>

                        <div>
                            <label className="mb-1.5 block text-xs font-bold text-slate-700 uppercase dark:text-slate-300">
                                Deskripsi Paket
                            </label>
                            <textarea
                                rows={3}
                                value={data.description}
                                onChange={(e) =>
                                    setData('description', e.target.value)
                                }
                                placeholder="Jelaskan cakupan materi dan target peserta..."
                                className="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm focus:border-[#2563EB] focus:outline-none dark:border-neutral-700 dark:bg-neutral-800"
                            />
                            {errors.description && (
                                <p className="mt-1 text-xs text-rose-600">
                                    {errors.description}
                                </p>
                            )}
                        </div>

                        <div className="grid gap-4 sm:grid-cols-2">
                            <div>
                                <label className="mb-1.5 block text-xs font-bold text-slate-700 uppercase dark:text-slate-300">
                                    Waktu Mulai Dibuka
                                </label>
                                <input
                                    type="datetime-local"
                                    value={data.start_at}
                                    onChange={(e) =>
                                        setData('start_at', e.target.value)
                                    }
                                    className="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm focus:border-[#2563EB] focus:outline-none dark:border-neutral-700 dark:bg-neutral-800"
                                />
                                {errors.start_at && (
                                    <p className="mt-1 text-xs text-rose-600">
                                        {errors.start_at}
                                    </p>
                                )}
                            </div>

                            <div>
                                <label className="mb-1.5 block text-xs font-bold text-slate-700 uppercase dark:text-slate-300">
                                    Waktu Ditutup
                                </label>
                                <input
                                    type="datetime-local"
                                    value={data.end_at}
                                    onChange={(e) =>
                                        setData('end_at', e.target.value)
                                    }
                                    className="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm focus:border-[#2563EB] focus:outline-none dark:border-neutral-700 dark:bg-neutral-800"
                                />
                                {errors.end_at && (
                                    <p className="mt-1 text-xs text-rose-600">
                                        {errors.end_at}
                                    </p>
                                )}
                            </div>
                        </div>

                        <div className="flex items-center gap-3 rounded-xl border border-slate-200 bg-slate-50 p-3.5 dark:border-neutral-800 dark:bg-neutral-800/50">
                            <input
                                id="is_active"
                                type="checkbox"
                                checked={data.is_active}
                                onChange={(e) =>
                                    setData('is_active', e.target.checked)
                                }
                                className="size-4 rounded border-slate-300 text-[#2563EB]"
                            />
                            <label
                                htmlFor="is_active"
                                className="text-sm font-semibold text-slate-800 dark:text-white"
                            >
                                Aktifkan Paket Try Out ini untuk seluruh siswa
                            </label>
                        </div>
                        {errors.is_active && <p className="-mt-3 text-xs text-rose-600">{errors.is_active}</p>}

                        <div className="flex justify-end gap-3 pt-2">
                            <Button
                                asChild
                                variant="outline"
                                className="rounded-xl"
                            >
                                <Link href={adminTryoutsIndex()}>Batal</Link>
                            </Button>
                            <Button
                                type="submit"
                                disabled={processing}
                                className="rounded-xl bg-[#2563EB] text-white hover:bg-[#1D4ED8]"
                            >
                                <Save className="mr-2 size-4" />
                                {processing
                                    ? 'Menyimpan...'
                                    : mode === 'create'
                                      ? 'Simpan & Buat 3 Bagian'
                                      : 'Simpan Perubahan'}
                            </Button>
                        </div>
                    </form>

                    <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs lg:col-span-5 dark:border-neutral-800 dark:bg-neutral-900">
                        <div className="mb-4 flex items-center gap-2.5">
                            <div className="flex size-10 items-center justify-center rounded-xl bg-blue-50 text-[#2563EB]">
                                <Layers className="size-5" />
                            </div>
                            <div>
                                <h2 className="text-base font-bold text-slate-900 dark:text-white">
                                    Bagian Standar TOEFL ITP
                                </h2>
                                <p className="text-xs text-slate-500">
                                    Dibuat otomatis; judul dan durasi dapat disesuaikan per bagian.
                                </p>
                            </div>
                        </div>

                        <div className="space-y-2.5">
                            {default_sections.map((sub) => (
                                <div
                                    key={sub.kind}
                                    className="flex items-center justify-between rounded-xl border border-slate-100 bg-[#F8FAFC] p-3 text-xs dark:border-neutral-800 dark:bg-neutral-800/40"
                                >
                                    <div className="flex items-center gap-2.5">
                                        <span className="inline-flex w-6 justify-center rounded bg-blue-50 px-1.5 py-0.5 font-mono font-bold text-[#2563EB]">
                                            {sub.position}
                                        </span>
                                        <div>
                                            <p className="font-bold text-slate-900 dark:text-white">
                                                {sub.title}
                                            </p>
                                            <p className="text-[11px] text-slate-500">
                                                {sub.parts.map((p) => `${p.label} (${p.question_count})`).join(' • ')}
                                            </p>
                                        </div>
                                    </div>
                                    <div className="text-right font-mono font-semibold text-slate-700 dark:text-slate-300">
                                        {sub.question_count} Soal •{' '}
                                        {sub.duration_minutes}m
                                    </div>
                                </div>
                            ))}
                        </div>
                    </div>
                </div>
            </div>
        </>
    );
}
