'use client';

import Link from 'next/link';
import {
    Clock,
    Edit,
    FileQuestion,
    FolderKanban,
    Layers,
    Plus,
    Trash2,
    Users,
} from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { adminSubtestsIndex, adminTryoutsCreate, adminTryoutsEdit, adminTryoutsIndex } from '@/routes';
import { api } from '@/lib/api/endpoints';
import { useVisit } from '@/hooks/use-visit';

interface AdminTryoutItem {
    id: number;
    code: string;
    title: string;
    description: string | null;
    start_at: string | null;
    end_at: string | null;
    is_active: boolean;
    questions_count: number;
    target_questions_count: number;
    duration_minutes: number;
    sections_count: number;
    sessions_count: number;
    created_at: string | null;
}

export default function AdminTryoutsIndex({
    items: tryouts = [],
}: {
    items: AdminTryoutItem[];
}) {
    const visit = useVisit();

    const handleDelete = (item: AdminTryoutItem) => {
        if (
            window.confirm(
                `Hapus paket Try Out "${item.title}" beserta seluruh bagian dan soal di dalamnya?`,
            )
        ) {
            void visit('delete', api.admin.tryout(item.id));
        }
    };

    return (
        <>
            <div className="flex flex-1 flex-col gap-6 bg-[#F8FAFC] p-4 md:p-6 dark:bg-neutral-950">
                <div className="flex flex-col justify-between gap-4 rounded-2xl border border-slate-200 bg-white p-6 shadow-xs sm:flex-row sm:items-center dark:border-neutral-800 dark:bg-neutral-900">
                    <div>
                        <span className="inline-flex items-center gap-1.5 rounded-full bg-blue-50 px-3 py-1 text-xs font-bold text-[#2563EB]">
                            <FolderKanban className="size-3.5" />
                            Panel Administrator
                        </span>
                        <h1 className="mt-1.5 text-2xl font-extrabold text-slate-900 dark:text-white">
                            Manajemen Paket Try Out TOEFL ITP
                        </h1>
                        <p className="text-sm text-slate-600 dark:text-slate-400">
                            Buat paket simulasi baru, atur durasi tiga bagian tes, serta kelola bank soal dan pembahasan.
                        </p>
                    </div>
                    <Button
                        asChild
                        className="rounded-xl bg-[#2563EB] text-white hover:bg-[#1D4ED8]"
                    >
                        <Link href={adminTryoutsCreate()}>
                            <Plus className="mr-2 size-4" />
                            Buat Paket Try Out Baru
                        </Link>
                    </Button>
                </div>

                <div className="grid gap-4">
                    {tryouts.map((item) => (
                        <div
                            key={item.id}
                            className="flex flex-col justify-between gap-4 rounded-2xl border border-slate-200 bg-white p-6 shadow-xs lg:flex-row lg:items-center dark:border-neutral-800 dark:bg-neutral-900"
                        >
                            <div className="space-y-2">
                                <div className="flex flex-wrap items-center gap-2">
                                    <span className="rounded-lg bg-blue-50 px-2.5 py-1 font-mono text-xs font-bold text-[#2563EB]">
                                        {item.code}
                                    </span>
                                    <Badge
                                        variant={
                                            item.is_active
                                                ? 'default'
                                                : 'secondary'
                                        }
                                        className={
                                            item.is_active
                                                ? 'bg-emerald-50 text-emerald-700 hover:bg-emerald-50'
                                                : ''
                                        }
                                    >
                                        {item.is_active ? 'Aktif' : 'Nonaktif'}
                                    </Badge>
                                </div>
                                <h2 className="text-lg font-bold text-slate-900 dark:text-white">
                                    {item.title}
                                </h2>
                                {item.description && (
                                    <p className="max-w-3xl text-xs text-slate-600 dark:text-slate-400">
                                        {item.description}
                                    </p>
                                )}
                                <div className="flex flex-wrap items-center gap-4 pt-1 text-xs text-slate-500">
                                    <span className="inline-flex items-center gap-1.5">
                                        <Layers className="size-3.5 text-[#2563EB]" />
                                        {item.sections_count} Bagian
                                    </span>
                                    <span className="inline-flex items-center gap-1.5">
                                        <FileQuestion className="size-3.5 text-[#2563EB]" />
                                        {item.questions_count} Soal Terinput (Target{' '}
                                        {item.target_questions_count})
                                    </span>
                                    <span className="inline-flex items-center gap-1.5">
                                        <Clock className="size-3.5 text-[#2563EB]" />
                                        {item.duration_minutes} Menit
                                    </span>
                                    <span className="inline-flex items-center gap-1.5">
                                        <Users className="size-3.5 text-[#2563EB]" />
                                        {item.sessions_count} Peserta
                                    </span>
                                </div>
                            </div>

                            <div className="flex flex-wrap items-center gap-2">
                                <Button
                                    asChild
                                    size="sm"
                                    className="rounded-xl bg-[#2563EB] text-white hover:bg-[#1D4ED8]"
                                >
                                    <Link href={adminSubtestsIndex(item.id)}>
                                        <Layers className="mr-1.5 size-4" />
                                        Kelola Bagian & Soal
                                    </Link>
                                </Button>
                                <Button
                                    asChild
                                    variant="outline"
                                    size="sm"
                                    className="rounded-xl"
                                >
                                    <Link href={adminTryoutsEdit(item.id)}>
                                        <Edit className="mr-1.5 size-4" />
                                        Edit Paket
                                    </Link>
                                </Button>
                                <Button
                                    type="button"
                                    variant="outline"
                                    size="sm"
                                    onClick={() => handleDelete(item)}
                                    aria-label={`Hapus paket ${item.code}`}
                                    className="rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50"
                                >
                                    <Trash2 className="size-4" />
                                </Button>
                            </div>
                        </div>
                    ))}
                </div>
            </div>
        </>
    );
}

