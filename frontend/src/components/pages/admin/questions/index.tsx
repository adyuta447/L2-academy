'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useForm } from '@/hooks/use-form';
import { ArrowLeft, CheckCircle2, Edit, FileQuestion, Music, Plus, Save, Sparkles, Trash2, X } from 'lucide-react';
import type { FormEvent } from 'react';
import { useState } from 'react';
import { toast } from 'sonner';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';
import { adminSubtestsIndex } from '@/routes';
import { useVisit } from '@/hooks/use-visit';
import { apiRequest } from '@/lib/api/request';
import { api } from '@/lib/api/endpoints';

type OptionLabel = 'A' | 'B' | 'C' | 'D';

const labels: OptionLabel[] = ['A', 'B', 'C', 'D'];

interface AdminQuestionRecord {
    id: number;
    number: number;
    position: number;
    part: string | null;
    question_type: string | null;
    stimulus_id: number | null;
    prompt: string;
    options: Record<OptionLabel, string>;
    answer_key: OptionLabel;
    explanation: string | null;
}

interface AdminStimulus {
    id: number;
    kind: 'audio' | 'passage';
    position: number;
    title: string | null;
    passage: string | null;
    transcript: string | null;
    audio_url: string | null;
    audio_duration_seconds: number | null;
    questions_count: number;
}

interface SectionPart {
    key: string;
    label: string;
    question_count: number;
    actual: number;
}

interface AdminQuestionsProps {
    tryout: {
        id: number;
        code: string;
        title: string;
        is_active: boolean;
        has_sessions: boolean;
    };
    section: {
        id: number;
        kind: 'listening' | 'structure' | 'reading';
        title: string;
        position: number;
        duration_minutes: number;
        question_count: number;
        actual_questions_count: number;
        parts: SectionPart[];
    };
    stimuli: AdminStimulus[];
    questions: AdminQuestionRecord[];
}

interface QuestionFormData extends Record<string, unknown> {
    stimulus_id: number | null;
    part: string | null;
    question_type: string | null;
    prompt: string;
    options: Record<OptionLabel, string>;
    answer_key: OptionLabel;
    explanation: string;
}

const emptyQuestion = (kind: AdminQuestionsProps['section']['kind'], parts: SectionPart[]): QuestionFormData => ({
    stimulus_id: null,
    part: kind === 'reading' ? null : (parts[0]?.key ?? null),
    question_type: kind === 'reading' ? (parts[0]?.key ?? null) : null,
    prompt: '',
    options: { A: '', B: '', C: '', D: '' },
    answer_key: 'A',
    explanation: '',
});

function StimulusPanel({ tryout, section, stimuli }: Pick<AdminQuestionsProps, 'tryout' | 'section' | 'stimuli'>) {
    const visit = useVisit();
    const router = useRouter();
    const isAudio = section.kind === 'listening';
    const [adding, setAdding] = useState(false);
    const [saving, setSaving] = useState(false);
    const [draft, setDraft] = useState({ title: '', passage: '', transcript: '', duration: '' });
    const [file, setFile] = useState<File | null>(null);

    const save = async (e: FormEvent) => {
        e.preventDefault();
        setSaving(true);
        const created = await apiRequest<{ stimulus?: AdminStimulus }>('post', api.admin.stimuli(tryout.id, section.id), {
            kind: isAudio ? 'audio' : 'passage',
            title: draft.title || null,
            passage: isAudio ? null : draft.passage || null,
            transcript: isAudio ? draft.transcript || null : null,
            audio_duration_seconds: isAudio && draft.duration ? Number(draft.duration) : null,
        });
        if (!created.ok || !created.data.stimulus) {
            setSaving(false);
            toast.error(created.data.message ?? Object.values(created.errors)[0] ?? 'Stimulus gagal disimpan.');
            return;
        }
        if (isAudio && file) {
            const body = new FormData();
            body.append('audio', file);
            if (draft.duration) {
                body.append('duration_seconds', draft.duration);
            }
            const uploaded = await apiRequest('post', api.admin.stimulusAudio(tryout.id, section.id, created.data.stimulus.id), body);
            if (!uploaded.ok) {
                toast.error(uploaded.data.message ?? Object.values(uploaded.errors)[0] ?? 'Audio gagal diunggah.');
            }
        }
        setSaving(false);
        setAdding(false);
        setDraft({ title: '', passage: '', transcript: '', duration: '' });
        setFile(null);
        router.refresh();
    };

    const remove = (s: AdminStimulus) => {
        if (window.confirm(`Hapus ${isAudio ? 'audio' : 'bacaan'} "${s.title ?? `#${s.id}`}"?`)) {
            void visit('delete', api.admin.stimulus(tryout.id, section.id, s.id));
        }
    };

    return (
        <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs dark:border-neutral-800 dark:bg-neutral-900">
            <div className="flex items-center justify-between">
                <h2 className="flex items-center gap-2 text-base font-bold text-slate-900 dark:text-white">
                    <Music className="size-4 text-[#2563EB]" />
                    {isAudio ? 'Audio Listening' : 'Bacaan Reading'} ({stimuli.length})
                </h2>
                <Button type="button" size="sm" variant="outline" disabled={tryout.has_sessions} onClick={() => setAdding((v) => !v)} className="h-8 rounded-lg text-xs">
                    <Plus className="mr-1.5 size-3.5" />
                    Tambah
                </Button>
            </div>

            {adding && (
                <form onSubmit={(e) => void save(e)} className="mt-4 space-y-3 rounded-xl border border-blue-100 bg-blue-50/40 p-4">
                    <input value={draft.title} onChange={(e) => setDraft({ ...draft, title: e.target.value })} placeholder="Judul" className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm" />
                    {isAudio ? (
                        <>
                            <textarea value={draft.transcript} onChange={(e) => setDraft({ ...draft, transcript: e.target.value })} rows={4} placeholder="Transkrip (tampil di pembahasan)" className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm" />
                            <div className="flex flex-wrap items-center gap-3">
                                <input type="file" accept="audio/mpeg,audio/wav,audio/ogg" onChange={(e) => setFile(e.target.files?.[0] ?? null)} className="text-xs" />
                                <input type="number" min={1} max={1800} value={draft.duration} onChange={(e) => setDraft({ ...draft, duration: e.target.value })} placeholder="Durasi (detik)" className="w-36 rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm" />
                            </div>
                        </>
                    ) : (
                        <textarea value={draft.passage} onChange={(e) => setDraft({ ...draft, passage: e.target.value })} rows={6} placeholder="Teks bacaan" required className="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm" />
                    )}
                    <Button type="submit" size="sm" disabled={saving} className="h-8 rounded-lg bg-[#2563EB] text-xs text-white">
                        <Save className="mr-1.5 size-3.5" />
                        {saving ? 'Menyimpan...' : 'Simpan'}
                    </Button>
                </form>
            )}

            <div className="mt-4 space-y-2">
                {stimuli.map((s) => (
                    <div key={s.id} className="flex items-center justify-between gap-3 rounded-xl border border-slate-100 bg-[#F8FAFC] p-3 text-xs dark:border-neutral-800 dark:bg-neutral-800/40">
                        <div className="min-w-0">
                            <p className="truncate font-bold text-slate-900 dark:text-white">
                                #{s.id} {s.title ?? (s.kind === 'audio' ? 'Audio' : 'Bacaan')}
                            </p>
                            <p className="text-[11px] text-slate-500">
                                {s.questions_count} soal
                                {s.kind === 'audio' && ` • ${s.audio_url ? `audio ${s.audio_duration_seconds ?? '?'}s` : 'belum ada berkas audio'}`}
                            </p>
                        </div>
                        <Button type="button" size="sm" variant="outline" disabled={tryout.has_sessions} onClick={() => remove(s)} aria-label={`Hapus ${s.title ?? "stimulus"}`} className="h-8 rounded-lg border-rose-200 text-rose-600 hover:bg-rose-50">
                            <Trash2 className="size-3.5" />
                        </Button>
                    </div>
                ))}
                {stimuli.length === 0 && <p className="text-xs text-slate-500">Belum ada {isAudio ? 'audio' : 'bacaan'}.</p>}
            </div>
        </div>
    );
}

export default function AdminQuestionsPage({ tryout, section, stimuli = [], questions = [] }: AdminQuestionsProps) {
    const [editingId, setEditingId] = useState<number | null>(null);
    const [showForm, setShowForm] = useState<boolean>(questions.length === 0);
    const usesStimulus = section.kind !== 'structure';
    const typeLabel = section.kind === 'reading' ? 'Jenis Soal' : 'Bagian';

    const { data, setData, post, put, processing, errors, reset } = useForm<QuestionFormData>(emptyQuestion(section.kind, section.parts));

    const openCreateForm = () => {
        setEditingId(null);
        setData(emptyQuestion(section.kind, section.parts));
        setShowForm(true);
    };

    const openEditForm = (q: AdminQuestionRecord) => {
        setEditingId(q.id);
        setData({
            stimulus_id: q.stimulus_id,
            part: q.part,
            question_type: q.question_type,
            prompt: q.prompt,
            options: q.options,
            answer_key: q.answer_key,
            explanation: q.explanation ?? '',
        });
        setShowForm(true);
    };

    const visit = useVisit();

    const handleSubmit = (e: FormEvent) => {
        e.preventDefault();
        const done = {
            onSuccess: () => {
                setShowForm(false);
                setEditingId(null);
                reset();
            },
        };

        if (editingId !== null) {
            put(api.admin.question(tryout.id, section.id, editingId), done);
        } else {
            post(api.admin.questions(tryout.id, section.id), done);
        }
    };

    const handleDelete = (q: AdminQuestionRecord) => {
        if (window.confirm(`Hapus Soal #${q.number} dari bagian ini?`)) {
            void visit('delete', api.admin.question(tryout.id, section.id, q.id));
        }
    };

    return (
        <>
            <title>{`Bank Soal ${section.title} • ${tryout.title} • Admin | L2 Academy`}</title>
            <div className="flex flex-1 flex-col gap-6 bg-[#F8FAFC] p-4 md:p-6 dark:bg-neutral-950">
                <div className="flex items-center justify-between">
                    <Button asChild variant="ghost" size="sm" className="rounded-xl text-slate-600">
                        <Link href={adminSubtestsIndex(tryout.id)}>
                            <ArrowLeft className="mr-2 size-4" />
                            Kembali ke Bagian Tes ({tryout.code})
                        </Link>
                    </Button>
                    <Button type="button" onClick={openCreateForm} className="rounded-xl bg-[#2563EB] text-white hover:bg-[#1D4ED8]">
                        <Plus className="mr-2 size-4" />
                        Tambah Soal & Pembahasan
                    </Button>
                </div>

                <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs dark:border-neutral-800 dark:bg-neutral-900">
                    <span className="rounded-lg bg-blue-50 px-2.5 py-1 font-mono text-xs font-extrabold text-[#2563EB]">Bagian #{section.position}</span>
                    <h1 className="mt-1.5 text-2xl font-extrabold text-slate-900 dark:text-white">{section.title}</h1>
                    <p className="text-xs text-slate-500">
                        Paket: {tryout.title} • Durasi {section.duration_minutes} Menit • Terinput {section.actual_questions_count} dari target {section.question_count} soal
                    </p>
                    <p className="mt-2 text-xs text-slate-500">{section.parts.map((p) => `${p.label}: ${p.actual}${p.question_count ? `/${p.question_count}` : ''}`).join(' • ')}</p>
                    {tryout.has_sessions && <p className="mt-3 rounded-lg bg-amber-50 px-3 py-2 text-xs font-semibold text-amber-800">Paket ini sudah memiliki percobaan: hanya redaksi dan pembahasan soal yang dapat diubah. Salin paketnya untuk perubahan lain.</p>}
                </div>

                {usesStimulus && <StimulusPanel tryout={tryout} section={section} stimuli={stimuli} />}

                {showForm && (
                    <form onSubmit={handleSubmit} className="space-y-5 rounded-2xl border-2 border-[#2563EB] bg-white p-6 shadow-md dark:bg-neutral-900">
                        <div className="flex items-center justify-between border-b border-slate-100 pb-4">
                            <h2 className="text-lg font-extrabold text-slate-900 dark:text-white">{editingId !== null ? 'Edit Butir Soal & Pembahasan' : 'Tambah Butir Soal Baru'}</h2>
                            <button type="button" onClick={() => setShowForm(false)} className="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700">
                                <X className="size-5" />
                            </button>
                        </div>

                        <div className="grid gap-4 sm:grid-cols-2">
                            <div>
                                <label className="mb-1 block text-xs font-bold text-slate-700 uppercase">{typeLabel}</label>
                                <select
                                    value={(section.kind === 'reading' ? data.question_type : data.part) ?? ''}
                                    onChange={(e) => setData(section.kind === 'reading' ? 'question_type' : 'part', e.target.value || null)}
                                    className="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm font-medium"
                                >
                                    {section.kind === 'reading' && <option value="">Tidak ditentukan</option>}
                                    {section.parts.map((p) => (
                                        <option key={p.key} value={p.key}>
                                            {p.label}
                                        </option>
                                    ))}
                                </select>
                                {(errors.part || errors.question_type) && <p className="mt-1 text-xs text-rose-600">{errors.part ?? errors.question_type}</p>}
                            </div>

                            {usesStimulus && (
                                <div>
                                    <label className="mb-1 block text-xs font-bold text-slate-700 uppercase">{section.kind === 'listening' ? 'Audio' : 'Bacaan'}</label>
                                    <select value={data.stimulus_id ?? ''} onChange={(e) => setData('stimulus_id', e.target.value ? Number(e.target.value) : null)} className="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm font-medium">
                                        <option value="">Tanpa {section.kind === 'listening' ? 'audio' : 'bacaan'}</option>
                                        {stimuli.map((s) => (
                                            <option key={s.id} value={s.id}>
                                                #{s.id} {s.title ?? (s.kind === 'audio' ? 'Audio' : 'Bacaan')}
                                            </option>
                                        ))}
                                    </select>
                                    {errors.stimulus_id && <p className="mt-1 text-xs text-rose-600">{errors.stimulus_id}</p>}
                                </div>
                            )}
                        </div>

                        <div>
                            <label className="mb-1 block text-xs font-bold text-slate-700 uppercase">Pertanyaan *</label>
                            <textarea rows={4} value={data.prompt} onChange={(e) => setData('prompt', e.target.value)} placeholder="Masukkan pertanyaan..." className="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm" required />
                            {errors.prompt && <p className="mt-1 text-xs text-rose-600">{errors.prompt}</p>}
                        </div>

                        <div className="space-y-2.5">
                            <label className="block text-xs font-bold text-slate-700 uppercase">Opsi Jawaban A–D (Pilih Satu Kunci Jawaban Benar) *</label>
                            {labels.map((label) => {
                                const isKey = data.answer_key === label;

                                return (
                                    <div key={label} className={cn('flex items-center gap-3 rounded-xl border p-3', isKey ? 'border-emerald-500 bg-emerald-50/50' : 'border-slate-200 bg-slate-50/50')}>
                                        <button
                                            type="button"
                                            onClick={() => setData('answer_key', label)}
                                            className={cn('flex size-8 shrink-0 items-center justify-center rounded-lg font-mono text-xs font-extrabold', isKey ? 'bg-emerald-600 text-white' : 'bg-white text-slate-700 ring-1 ring-slate-300')}
                                            title="Klik untuk jadikan Kunci Jawaban"
                                        >
                                            {label}
                                        </button>
                                        <input
                                            type="text"
                                            value={data.options[label]}
                                            onChange={(e) => setData('options', { ...data.options, [label]: e.target.value })}
                                            placeholder={`Teks opsi ${label}...`}
                                            className="flex-1 rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                                            required
                                        />
                                        <button type="button" onClick={() => setData('answer_key', label)} className={cn('rounded-lg px-2.5 py-1 text-xs font-bold', isKey ? 'bg-emerald-600 text-white' : 'text-slate-500 hover:bg-slate-200')}>
                                            {isKey ? '✓ Kunci' : 'Set Kunci'}
                                        </button>
                                    </div>
                                );
                            })}
                            {errors.options && <p className="text-xs text-rose-600">{errors.options}</p>}
                        </div>

                        <div>
                            <label className="mb-1 block text-xs font-bold text-[#2563EB] uppercase">Pembahasan (Ditampilkan ke Siswa Setelah Ujian)</label>
                            <textarea rows={4} value={data.explanation} onChange={(e) => setData('explanation', e.target.value)} placeholder="Jelaskan mengapa jawaban tersebut benar..." className="w-full rounded-xl border border-blue-200 bg-blue-50/20 px-3.5 py-2.5 text-sm" />
                        </div>

                        <div className="flex justify-end gap-3 pt-2">
                            <Button type="button" variant="outline" onClick={() => setShowForm(false)} className="rounded-xl">
                                Batal
                            </Button>
                            <Button type="submit" disabled={processing} className="rounded-xl bg-[#2563EB] text-white hover:bg-[#1D4ED8]">
                                <Save className="mr-2 size-4" />
                                {processing ? 'Menyimpan...' : editingId !== null ? 'Simpan Perubahan Soal' : 'Simpan Soal Baru'}
                            </Button>
                        </div>
                    </form>
                )}

                <div className="space-y-4">
                    {questions.length === 0 ? (
                        <div className="rounded-2xl border border-slate-200 bg-white p-12 text-center">
                            <FileQuestion className="mx-auto mb-3 size-10 text-slate-400" />
                            <h3 className="text-base font-bold text-slate-900">Belum Ada Soal pada Bagian Ini</h3>
                            <p className="mt-1 text-xs text-slate-500">Klik tombol &ldquo;Tambah Soal & Pembahasan&rdquo; untuk mulai mengisi bank soal.</p>
                        </div>
                    ) : (
                        questions.map((q) => {
                            const stimulus = stimuli.find((s) => s.id === q.stimulus_id);

                            return (
                                <div key={q.id} className="rounded-2xl border border-slate-200 bg-white p-6 shadow-xs dark:border-neutral-800 dark:bg-neutral-900">
                                    <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-3.5">
                                        <div className="flex items-center gap-2">
                                            <span className="rounded-lg bg-[#2563EB] px-2.5 py-1 font-mono text-xs font-extrabold text-white">Soal #{q.number}</span>
                                            {(q.part ?? q.question_type) && <span className="rounded-md bg-slate-100 px-2.5 py-1 text-xs font-semibold text-slate-700">{(q.part ?? q.question_type)?.replaceAll('_', ' ')}</span>}
                                            {stimulus && <span className="rounded-md bg-slate-100 px-2.5 py-1 text-xs font-semibold text-slate-700">#{stimulus.id} {stimulus.title ?? ''}</span>}
                                        </div>
                                        <div className="flex items-center gap-2">
                                            <Button type="button" size="sm" variant="outline" onClick={() => openEditForm(q)} className="h-8 rounded-lg text-xs">
                                                <Edit className="mr-1.5 size-3.5" />
                                                Edit Soal & Pembahasan
                                            </Button>
                                            <Button type="button" size="sm" variant="outline" onClick={() => handleDelete(q)} aria-label={`Hapus Soal #${q.number}`} className="h-8 rounded-lg border-rose-200 text-xs text-rose-600 hover:bg-rose-50">
                                                <Trash2 className="size-3.5" />
                                            </Button>
                                        </div>
                                    </div>

                                    <p className="mt-4 text-sm font-semibold whitespace-pre-line text-slate-900 dark:text-white">{q.prompt}</p>

                                    <div className="mt-3 grid gap-2 sm:grid-cols-2">
                                        {labels.map((label) => {
                                            const isKey = q.answer_key === label;

                                            return (
                                                <div key={label} className={cn('flex items-start gap-2.5 rounded-xl border p-3 text-xs', isKey ? 'border-emerald-500 bg-emerald-50/70 font-semibold text-emerald-900' : 'border-slate-200 bg-slate-50/50 text-slate-700')}>
                                                    <span className={cn('flex size-6 shrink-0 items-center justify-center rounded font-mono font-bold', isKey ? 'bg-emerald-600 text-white' : 'bg-slate-200 text-slate-700')}>{label}</span>
                                                    <span className="flex-1 pt-0.5">{q.options[label]}</span>
                                                    {isKey && <CheckCircle2 className="size-4 shrink-0 text-emerald-600" />}
                                                </div>
                                            );
                                        })}
                                    </div>

                                    {q.explanation && (
                                        <div className="mt-4 rounded-xl border border-blue-100 bg-[#EFF6FF]/60 p-4 text-xs leading-relaxed text-slate-800">
                                            <span className="mb-1 flex items-center gap-1.5 font-extrabold text-[#2563EB] uppercase">
                                                <Sparkles className="size-3.5" />
                                                Pembahasan:
                                            </span>
                                            {q.explanation}
                                        </div>
                                    )}
                                </div>
                            );
                        })
                    )}
                </div>
            </div>
        </>
    );
}
