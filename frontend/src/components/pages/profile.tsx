'use client';

import { Form } from '@/components/form';
import Link from 'next/link';
import { useVisit } from '@/hooks/use-visit';
import { useForm } from '@/hooks/use-form';
import { useUser } from '@/hooks/use-user';
import { type ChangeEvent, type FormEvent, useRef, useState } from 'react';
import DeleteUser from '@/components/delete-user';
import InputError from '@/components/input-error';
import PasswordInput from '@/components/password-input';
import ProdiSelectDropdown from '@/components/prodi-select-dropdown';
import PtnSelectDropdown, {
    type PtnOption,
} from '@/components/ptn-select-dropdown';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { useInitials } from '@/hooks/use-initials';
import { cn } from '@/lib/utils';
import { AlertCircle, CheckCircle2, Info } from 'lucide-react';
import { dashboard, profileEdit } from '@/routes';
import { api } from '@/lib/api/endpoints';

const FALLBACK_PTN_LIST: PtnOption[] = [
    {
        id: 321,
        id_ptn: 321,
        kode_ptn: '321',
        nama: 'UNIVERSITAS INDONESIA',
        nama_prov1: 'DKI Jakarta',
        nama_kota: 'Kota Depok',
        is_akademik: true,
        is_ptnbh: true,
        program_studis: [
            { nama: 'ILMU KOMPUTER', jenjang: 'S1' },
            { nama: 'SISTEM INFORMASI', jenjang: 'S1' },
            { nama: 'PENDIDIKAN DOKTER', jenjang: 'S1' },
            { nama: 'ILMU HUKUM', jenjang: 'S1' },
            { nama: 'MANAJEMEN', jenjang: 'S1' },
            { nama: 'AKUNTANSI', jenjang: 'S1' },
            { nama: 'PSIKOLOGI', jenjang: 'S1' },
            { nama: 'TEKNIK INDUSTRI', jenjang: 'S1' },
            { nama: 'TEKNIK SIPIL', jenjang: 'S1' },
            { nama: 'ARSITEKTUR', jenjang: 'S1' },
        ],
    },
    {
        id: 332,
        id_ptn: 332,
        kode_ptn: '332',
        nama: 'INSTITUT TEKNOLOGI BANDUNG',
        nama_prov1: 'Jawa Barat',
        nama_kota: 'Kota Bandung',
        is_akademik: true,
        is_ptnbh: true,
        program_studis: [
            {
                nama: 'SEKOLAH TEKNIK ELEKTRO DAN INFORMATIKA (STEI) - KOMPUTASI',
                jenjang: 'S1',
            },
            {
                nama: 'SEKOLAH TEKNIK ELEKTRO DAN INFORMATIKA (STEI) - REKAYASA',
                jenjang: 'S1',
            },
            { nama: 'FAKULTAS TEKNIK PERTAMBANGAN DAN PERMINYAKAN (FTTM)', jenjang: 'S1' },
            { nama: 'FAKULTAS TEKNOLOGI INDUSTRI (FTI)', jenjang: 'S1' },
            { nama: 'FAKULTAS TEKNIK MESIN DAN DIRGANTARA (FTMD)', jenjang: 'S1' },
            { nama: 'FAKULTAS TEKNIK SIPIL DAN LINGKUNGAN (FTSL)', jenjang: 'S1' },
            { nama: 'SEKOLAH BISNIS DAN MANAJEMEN (SBM)', jenjang: 'S1' },
        ],
    },
    {
        id: 361,
        id_ptn: 361,
        kode_ptn: '361',
        nama: 'UNIVERSITAS GADJAH MADA',
        nama_prov1: 'DI Yogyakarta',
        nama_kota: 'Kab. Sleman',
        is_akademik: true,
        is_ptnbh: true,
        program_studis: [
            { nama: 'KEDOKTERAN', jenjang: 'S1' },
            { nama: 'ILMU KOMPUTER', jenjang: 'S1' },
            { nama: 'TEKNOLOGI INFORMASI', jenjang: 'S1' },
            { nama: 'MANAJEMEN', jenjang: 'S1' },
            { nama: 'AKUNTANSI', jenjang: 'S1' },
            { nama: 'PSIKOLOGI', jenjang: 'S1' },
            { nama: 'HUKUM', jenjang: 'S1' },
        ],
    },
    {
        id: 381,
        id_ptn: 381,
        kode_ptn: '381',
        nama: 'UNIVERSITAS AIRLANGGA',
        nama_prov1: 'Jawa Timur',
        nama_kota: 'Kota Surabaya',
        is_akademik: true,
        is_ptnbh: true,
        program_studis: [
            { nama: 'KEDOKTERAN', jenjang: 'S1' },
            { nama: 'KEDOKTERAN GIGI', jenjang: 'S1' },
            { nama: 'FARMASI', jenjang: 'S1' },
            { nama: 'SISTEM INFORMASI', jenjang: 'S1' },
            { nama: 'MANAJEMEN', jenjang: 'S1' },
            { nama: 'ILMU HUKUM', jenjang: 'S1' },
        ],
    },
    {
        id: 382,
        id_ptn: 382,
        kode_ptn: '382',
        nama: 'INSTITUT TEKNOLOGI SEPULUH NOPEMBER',
        nama_prov1: 'Jawa Timur',
        nama_kota: 'Kota Surabaya',
        is_akademik: true,
        is_ptnbh: true,
        program_studis: [
            { nama: 'TEKNIK INFORMATIKA', jenjang: 'S1' },
            { nama: 'SISTEM INFORMASI', jenjang: 'S1' },
            { nama: 'TEKNIK INDUSTRI', jenjang: 'S1' },
            { nama: 'TEKNIK ELEKTRO', jenjang: 'S1' },
            { nama: 'TEKNIK MESIN', jenjang: 'S1' },
        ],
    },
    {
        id: 333,
        id_ptn: 333,
        kode_ptn: '333',
        nama: 'UNIVERSITAS PADJADJARAN',
        nama_prov1: 'Jawa Barat',
        nama_kota: 'Kab. Sumedang',
        is_akademik: true,
        is_ptnbh: true,
        program_studis: [
            { nama: 'PENDIDIKAN DOKTER', jenjang: 'S1' },
            { nama: 'TEKNIK INFORMATIKA', jenjang: 'S1' },
            { nama: 'PSIKOLOGI', jenjang: 'S1' },
            { nama: 'ILMU HUKUM', jenjang: 'S1' },
            { nama: 'MANAJEMEN', jenjang: 'S1' },
        ],
    },
    {
        id: 355,
        id_ptn: 355,
        kode_ptn: '355',
        nama: 'UNIVERSITAS DIPONEGORO',
        nama_prov1: 'Jawa Tengah',
        nama_kota: 'Kota Semarang',
        is_akademik: true,
        is_ptnbh: true,
        program_studis: [
            { nama: 'KEDOKTERAN', jenjang: 'S1' },
            { nama: 'INFORMATIKA', jenjang: 'S1' },
            { nama: 'PSIKOLOGI', jenjang: 'S1' },
            { nama: 'HUKUM', jenjang: 'S1' },
            { nama: 'MANAJEMEN', jenjang: 'S1' },
        ],
    },
    {
        id: 372,
        id_ptn: 372,
        kode_ptn: '372',
        nama: 'UNIVERSITAS BRAWIJAYA',
        nama_prov1: 'Jawa Timur',
        nama_kota: 'Kota Malang',
        is_akademik: true,
        is_ptnbh: true,
        program_studis: [
            { nama: 'KEDOKTERAN', jenjang: 'S1' },
            { nama: 'TEKNIK INFORMATIKA', jenjang: 'S1' },
            { nama: 'SISTEM INFORMASI', jenjang: 'S1' },
            { nama: 'ILMU HUKUM', jenjang: 'S1' },
            { nama: 'MANAJEMEN', jenjang: 'S1' },
        ],
    },
];

interface TryoutSummary {
    completed_count: number;
    best_score: number | null;
    avg_score: number | null;
}

export interface ProfilePageProps {
    mustVerifyEmail: boolean;
    status?: string;
    passwordRules: string;
    tryoutSummary: TryoutSummary;
    ptns?: PtnOption[];
}

type SectionTab = 'identity' | 'ptn' | 'security';

export interface SnpmbRuleEvaluation {
    isValid: boolean;
    totalFilled: number;
    countS1: number;
    countD4: number;
    countD3: number;
    countVokasi: number;
    message: string;
    warningType: 'neutral' | 'success' | 'warning' | 'error';
}

export function evaluateSnpmbRules(data: {
    target_ptn: string;
    target_major: string;
    target_jenjang?: string | null;
    target_ptn_2: string;
    target_major_2: string;
    target_jenjang_2?: string | null;
    target_ptn_3: string;
    target_major_3: string;
    target_jenjang_3?: string | null;
    target_ptn_4: string;
    target_major_4: string;
    target_jenjang_4?: string | null;
}): SnpmbRuleEvaluation {
    const rawChoices = [
        { index: 1, ptn: data.target_ptn || '', major: data.target_major || '', jenjang: data.target_jenjang || '' },
        { index: 2, ptn: data.target_ptn_2 || '', major: data.target_major_2 || '', jenjang: data.target_jenjang_2 || '' },
        { index: 3, ptn: data.target_ptn_3 || '', major: data.target_major_3 || '', jenjang: data.target_jenjang_3 || '' },
        { index: 4, ptn: data.target_ptn_4 || '', major: data.target_major_4 || '', jenjang: data.target_jenjang_4 || '' },
    ];

    const filled = rawChoices.filter((c) => c.ptn.trim() !== '' && c.major.trim() !== '');
    const totalFilled = filled.length;

    if (totalFilled === 0) {
        return {
            isValid: true,
            totalFilled: 0,
            countS1: 0,
            countD4: 0,
            countD3: 0,
            countVokasi: 0,
            message: 'Belum ada target PTN & Program Studi yang dipilih.',
            warningType: 'neutral',
        };
    }

    let sawEmpty = false;
    for (const c of rawChoices) {
        const isFilled = c.ptn.trim() !== '' && c.major.trim() !== '';
        if (isFilled && sawEmpty) {
            return {
                isValid: false,
                totalFilled,
                countS1: 0,
                countD4: 0,
                countD3: 0,
                countVokasi: 0,
                message: `Pilihan ${c.index} tidak boleh diisi jika pilihan sebelumnya masih kosong. Urutan pilihan menyatakan prioritas.`,
                warningType: 'error',
            };
        }
        if (!isFilled) {
            sawEmpty = true;
        }
    }

    const seen = new Map<string, number>();
    for (const c of filled) {
        const key = `${c.ptn.trim().toLowerCase()}|||${c.major.trim().toLowerCase()}`;
        if (seen.has(key)) {
            return {
                isValid: false,
                totalFilled,
                countS1: 0,
                countD4: 0,
                countD3: 0,
                countVokasi: 0,
                message: `Pilihan ${c.index} sama dengan Pilihan ${seen.get(key)}. Program studi yang dipilih tidak boleh duplikat.`,
                warningType: 'error',
            };
        }
        seen.set(key, c.index);
    }

    let countS1 = 0;
    let countD4 = 0;
    let countD3 = 0;

    for (const c of filled) {
        let j = (c.jenjang || '').toUpperCase();
        if (!j) {
            const m = c.major.toUpperCase();
            if (m.includes('D3') || m.includes('D-3') || m.includes('DIPLOMA TIGA') || m.includes('DIPLOMA 3')) {
                j = 'D3';
            } else if (m.includes('D4') || m.includes('D-4') || m.includes('SARJANA TERAPAN') || m.includes('DIPLOMA EMPAT') || m.includes('DIPLOMA 4')) {
                j = 'D4';
            } else {
                j = 'S1';
            }
        }
        if (j === 'D3') {
            countD3++;
        } else if (j === 'D4') {
            countD4++;
        } else {
            countS1++;
        }
    }

    const countVokasi = countD4 + countD3;

    if (totalFilled === 1) {
        return {
            isValid: true,
            totalFilled,
            countS1,
            countD4,
            countD3,
            countVokasi,
            message: 'Sesuai ketentuan SNBT: 1 Pilihan bebas di program apapun (Sarjana, D4, atau D3).',
            warningType: 'success',
        };
    }

    if (totalFilled === 2) {
        return {
            isValid: true,
            totalFilled,
            countS1,
            countD4,
            countD3,
            countVokasi,
            message: 'Sesuai ketentuan SNBT: 2 Pilihan bebas memilih kombinasi akademik dan/atau vokasi.',
            warningType: 'success',
        };
    }

    if (totalFilled === 3) {
        const isValid =
            (countS1 === 2 && countVokasi === 1) ||
            (countS1 === 1 && countVokasi === 2) ||
            (countS1 === 0 && countVokasi === 3 && countD3 >= 1);

        if (isValid) {
            return {
                isValid: true,
                totalFilled,
                countS1,
                countD4,
                countD3,
                countVokasi,
                message: 'Sesuai ketentuan SNBT: 3 Pilihan kombinasi akademik & vokasi.',
                warningType: 'success',
            };
        }

        if (countS1 === 3) {
            return {
                isValid: false,
                totalFilled,
                countS1,
                countD4,
                countD3,
                countVokasi,
                message: 'Ketentuan 3 Pilihan: Tidak boleh memilih 3 Program Sarjana (S1). Wajib menyertakan minimal 1 program vokasi (D4 atau D3).',
                warningType: 'error',
            };
        }

        if (countS1 === 0 && countD3 === 0) {
            return {
                isValid: false,
                totalFilled,
                countS1,
                countD4,
                countD3,
                countVokasi,
                message: 'Ketentuan 3 Pilihan Vokasi: Minimal harus ada 1 program studi Diploma Tiga (D3).',
                warningType: 'error',
            };
        }

        return {
            isValid: false,
            totalFilled,
            countS1,
            countD4,
            countD3,
            countVokasi,
            message: 'Kombinasi 3 pilihan tidak memenuhi ketentuan resmi SNBT (2 Akademik & 1 Vokasi, 1 Akademik & 2 Vokasi, atau 3 Vokasi min. 1 D3).',
            warningType: 'error',
        };
    }

    if (totalFilled === 4) {
        const isValid =
            (countS1 === 2 && countVokasi === 2 && countD3 >= 1) ||
            (countS1 === 1 && countVokasi === 3 && countD3 >= 1);

        if (isValid) {
            return {
                isValid: true,
                totalFilled,
                countS1,
                countD4,
                countD3,
                countVokasi,
                message: 'Sesuai ketentuan SNBT: 4 Pilihan kombinasi akademik & vokasi dengan minimal 1 Diploma Tiga (D3).',
                warningType: 'success',
            };
        }

        if (countS1 > 2) {
            return {
                isValid: false,
                totalFilled,
                countS1,
                countD4,
                countD3,
                countVokasi,
                message: 'Ketentuan 4 Pilihan: Maksimal hanya 2 Program Sarjana (S1). Wajib menyertakan minimal 1 program Diploma Tiga (D3).',
                warningType: 'error',
            };
        }

        if (countD3 < 1) {
            return {
                isValid: false,
                totalFilled,
                countS1,
                countD4,
                countD3,
                countVokasi,
                message: 'Ketentuan 4 Pilihan: Wajib menyertakan minimal 1 program studi Diploma Tiga (D3).',
                warningType: 'error',
            };
        }

        if (countS1 === 0) {
            return {
                isValid: false,
                totalFilled,
                countS1,
                countD4,
                countD3,
                countVokasi,
                message: 'Ketentuan 4 Pilihan: Harus memuat minimal 1 program akademik (Sarjana S1).',
                warningType: 'error',
            };
        }

        return {
            isValid: false,
            totalFilled,
            countS1,
            countD4,
            countD3,
            countVokasi,
            message: 'Kombinasi 4 pilihan tidak memenuhi ketentuan resmi SNBT (2 Akademik & 2 Vokasi [min 1 D3], atau 1 Akademik & 3 Vokasi [min 1 D3]).',
            warningType: 'error',
        };
    }

    return {
        isValid: true,
        totalFilled,
        countS1,
        countD4,
        countD3,
        countVokasi,
        message: '',
        warningType: 'neutral',
    };
}

export default function ProfilePage({
    mustVerifyEmail,
    status,
    passwordRules,
    tryoutSummary,
    ptns = FALLBACK_PTN_LIST,
}: ProfilePageProps) {
    const user = useUser();
    const visit = useVisit();
    const [verificationSent, setVerificationSent] = useState(status === 'verification-link-sent');
    const getInitials = useInitials();

    const ptnOptions = ptns.length > 0 ? ptns : FALLBACK_PTN_LIST;

    const [activeTab, setActiveTab] = useState<SectionTab>('identity');
    const [avatarPreview, setAvatarPreview] = useState<string | null>(null);
    const [avatarClientError, setAvatarClientError] = useState<string | null>(
        null,
    );
    const fileInputRef = useRef<HTMLInputElement>(null);

    const passwordInput = useRef<HTMLInputElement>(null);
    const currentPasswordInput = useRef<HTMLInputElement>(null);

    const { data, setData, post, processing, errors, recentlySuccessful } =
        useForm<{
            _method: 'PATCH';
            name: string;
            username: string;
            email: string;
            phone_number: string;
            target_ptn: string;
            target_major: string;
            target_jenjang: string;
            target_ptn_2: string;
            target_major_2: string;
            target_jenjang_2: string;
            target_ptn_3: string;
            target_major_3: string;
            target_jenjang_3: string;
            target_ptn_4: string;
            target_major_4: string;
            target_jenjang_4: string;
            bio: string;
            avatar: File | null;
            remove_avatar: boolean;
        }>({
            _method: 'PATCH',
            name: user.name ?? '',
            username: user.username ?? '',
            email: user.email ?? '',
            phone_number: user.phone_number ?? '',
            target_ptn: user.target_ptn ?? '',
            target_major: user.target_major ?? '',
            target_jenjang: user.target_jenjang ?? '',
            target_ptn_2: user.target_ptn_2 ?? '',
            target_major_2: user.target_major_2 ?? '',
            target_jenjang_2: user.target_jenjang_2 ?? '',
            target_ptn_3: user.target_ptn_3 ?? '',
            target_major_3: user.target_major_3 ?? '',
            target_jenjang_3: user.target_jenjang_3 ?? '',
            target_ptn_4: user.target_ptn_4 ?? '',
            target_major_4: user.target_major_4 ?? '',
            target_jenjang_4: user.target_jenjang_4 ?? '',
            bio: user.bio ?? '',
            avatar: null,
            remove_avatar: false,
        });

    const ruleEval = evaluateSnpmbRules(data);

    const activeAvatarUrl = data.remove_avatar
        ? null
        : (avatarPreview ?? user.avatar ?? null);

    const handleAvatarChange = (e: ChangeEvent<HTMLInputElement>) => {
        const file = e.target.files?.[0];
        if (!file) {
            return;
        }

        const validTypes = [
            'image/jpeg',
            'image/jpg',
            'image/png',
            'image/webp',
        ];
        if (!validTypes.includes(file.type)) {
            setAvatarClientError('Format gambar harus JPG, PNG, atau WEBP.');
            return;
        }

        if (file.size > 2 * 1024 * 1024) {
            setAvatarClientError('Ukuran gambar maksimal 2MB.');
            return;
        }

        setAvatarClientError(null);
        setData((prev) => ({
            ...prev,
            avatar: file,
            remove_avatar: false,
        }));

        const reader = new FileReader();
        reader.onload = (ev) => {
            setAvatarPreview(ev.target?.result as string);
        };
        reader.readAsDataURL(file);
    };

    const handleRemoveAvatar = () => {
        setAvatarPreview(null);
        setAvatarClientError(null);
        if (fileInputRef.current) {
            fileInputRef.current.value = '';
        }

        if (user.avatar) {
            void visit('delete', api.profile.avatar, undefined, {
                onSuccess: () => {
                    setData((prev) => ({
                        ...prev,
                        avatar: null,
                        remove_avatar: false,
                    }));
                },
            });
        } else {
            setData((prev) => ({
                ...prev,
                avatar: null,
                remove_avatar: true,
            }));
        }
    };

    const handlePtnChange = (index: 1 | 2 | 3 | 4, newPtnValue: string) => {
        const ptnKey = index === 1 ? 'target_ptn' : (`target_ptn_${index}` as const);
        const majorKey = index === 1 ? 'target_major' : (`target_major_${index}` as const);
        const jenjangKey = index === 1 ? 'target_jenjang' : (`target_jenjang_${index}` as const);

        const currentPtn = (data[ptnKey] as string) || '';
        const ptnChanged =
            newPtnValue.trim().toLowerCase() !==
            currentPtn.trim().toLowerCase();

        setData((prev) => ({
            ...prev,
            [ptnKey]: newPtnValue,
            [majorKey]: ptnChanged ? '' : prev[majorKey],
            [jenjangKey]: ptnChanged ? '' : prev[jenjangKey],
        }));
    };

    const handleProdiChange = (
        index: 1 | 2 | 3 | 4,
        newMajorValue: string,
        prodiJenjang?: string | null,
    ) => {
        const majorKey = index === 1 ? 'target_major' : (`target_major_${index}` as const);
        const jenjangKey = index === 1 ? 'target_jenjang' : (`target_jenjang_${index}` as const);

        let jenjang = prodiJenjang || '';
        if (!jenjang && newMajorValue) {
            const upper = newMajorValue.toUpperCase();
            if (
                upper.includes('D3') ||
                upper.includes('D-3') ||
                upper.includes('DIPLOMA TIGA') ||
                upper.includes('DIPLOMA 3')
            ) {
                jenjang = 'D3';
            } else if (
                upper.includes('D4') ||
                upper.includes('D-4') ||
                upper.includes('SARJANA TERAPAN') ||
                upper.includes('DIPLOMA EMPAT') ||
                upper.includes('DIPLOMA 4')
            ) {
                jenjang = 'D4';
            } else {
                jenjang = 'S1';
            }
        }

        setData((prev) => ({
            ...prev,
            [majorKey]: newMajorValue,
            [jenjangKey]: jenjang,
        }));
    };

    const handleClearChoice = (index: 1 | 2 | 3 | 4) => {
        const ptnKey = index === 1 ? 'target_ptn' : (`target_ptn_${index}` as const);
        const majorKey = index === 1 ? 'target_major' : (`target_major_${index}` as const);
        const jenjangKey = index === 1 ? 'target_jenjang' : (`target_jenjang_${index}` as const);

        setData((prev) => ({
            ...prev,
            [ptnKey]: '',
            [majorKey]: '',
            [jenjangKey]: '',
        }));
    };

    const handleSwapPtnChoices = () => {
        setData((prev) => ({
            ...prev,
            target_ptn: prev.target_ptn_2,
            target_major: prev.target_major_2,
            target_jenjang: prev.target_jenjang_2,
            target_ptn_2: prev.target_ptn,
            target_major_2: prev.target_major,
            target_jenjang_2: prev.target_jenjang,
        }));
    };

    const handleProfileSubmit = (e: FormEvent) => {
        e.preventDefault();
        post(api.profile.update, {
            forceFormData: true,
            onSuccess: () => {
                setData('avatar', null);
            },
        });
    };

    return (
        <>

            <div className="flex flex-1 flex-col gap-6 bg-[#F8FAFC] p-4 md:p-6 dark:bg-neutral-950">
                <div className="mx-auto flex w-full max-w-4xl flex-col gap-6">
                    <div className="rounded-xl border border-slate-200 bg-white p-5 sm:p-6 dark:border-neutral-800 dark:bg-neutral-900">
                        <div className="flex flex-col justify-between gap-5 sm:flex-row sm:items-center">
                            <div className="flex items-center gap-4">
                                <Avatar className="size-14 shrink-0 overflow-hidden rounded-full border border-slate-200 dark:border-neutral-700">
                                    <AvatarImage
                                        src={activeAvatarUrl ?? undefined}
                                        alt={data.name || user.name}
                                        className="object-cover"
                                    />
                                    <AvatarFallback className="bg-slate-100 text-base font-bold text-slate-700 dark:bg-neutral-800 dark:text-white">
                                        {getInitials(data.name || user.name)}
                                    </AvatarFallback>
                                </Avatar>

                                <div className="min-w-0">
                                    <h1 className="truncate text-lg font-bold tracking-tight text-slate-900 dark:text-white">
                                        {data.name || user.name}
                                    </h1>
                                    <p className="truncate text-xs text-slate-500 dark:text-slate-400">
                                        {data.username
                                            ? `@${data.username}`
                                            : user.email}
                                    </p>
                                    <div className="mt-2 flex flex-wrap items-center gap-2 text-xs">
                                        {[
                                            {
                                                num: 1,
                                                ptn: data.target_ptn,
                                                major: data.target_major,
                                                jenjang: data.target_jenjang,
                                            },
                                            {
                                                num: 2,
                                                ptn: data.target_ptn_2,
                                                major: data.target_major_2,
                                                jenjang: data.target_jenjang_2,
                                            },
                                            {
                                                num: 3,
                                                ptn: data.target_ptn_3,
                                                major: data.target_major_3,
                                                jenjang: data.target_jenjang_3,
                                            },
                                            {
                                                num: 4,
                                                ptn: data.target_ptn_4,
                                                major: data.target_major_4,
                                                jenjang: data.target_jenjang_4,
                                            },
                                        ].map((item) => {
                                            if (!item.ptn && item.num > 2) {
                                                return null;
                                            }

                                            return (
                                                <></>
                                            );
                                        })}
                                    </div>
                                </div>
                            </div>

                            <div className="grid shrink-0 grid-cols-3 gap-4 border-t border-slate-100 pt-4 text-left sm:border-t-0 sm:border-l sm:pt-0 sm:pl-6 dark:border-neutral-800">
                                <div>
                                    <span className="block text-[11px] font-medium text-slate-500">
                                        Try Out
                                    </span>
                                    <span className="font-mono text-base font-bold tabular-nums text-slate-900 dark:text-white">
                                        {tryoutSummary?.completed_count ?? 0}
                                    </span>
                                </div>
                                <div>
                                    <span className="block text-[11px] font-medium text-slate-500">
                                        IRT Tertinggi
                                    </span>
                                    <span className="font-mono text-base font-bold tabular-nums text-[#2563EB]">
                                        {tryoutSummary?.best_score
                                            ? tryoutSummary.best_score.toFixed(1)
                                            : '—'}
                                    </span>
                                </div>
                                <div>
                                    <span className="block text-[11px] font-medium text-slate-500">
                                        Rerata IRT
                                    </span>
                                    <span className="font-mono text-base font-bold tabular-nums text-slate-900 dark:text-white">
                                        {tryoutSummary?.avg_score
                                            ? tryoutSummary.avg_score.toFixed(1)
                                            : '—'}
                                    </span>
                                </div>
                            </div>
                        </div>

                        <div className="mt-6 flex gap-6 border-b border-slate-200 dark:border-neutral-800">
                            {(
                                [
                                    { id: 'identity', label: 'Profil Akun' },
                                    {
                                        id: 'ptn',
                                        label: 'Target PTN',
                                    },
                                    {
                                        id: 'security',
                                        label: 'Password & Keamanan',
                                    },
                                ] as const
                            ).map((tab) => {
                                const isSelected = activeTab === tab.id;
                                return (
                                    <button
                                        key={tab.id}
                                        type="button"
                                        onClick={() => setActiveTab(tab.id)}
                                        className={cn(
                                            'relative pb-3 text-sm font-semibold whitespace-nowrap transition-colors',
                                            isSelected
                                                ? 'text-[#2563EB]'
                                                : 'text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white',
                                        )}
                                    >
                                        {tab.label}
                                        {isSelected && (
                                            <span className="absolute inset-x-0 bottom-0 h-0.5 bg-[#2563EB]" />
                                        )}
                                    </button>
                                );
                            })}
                        </div>
                    </div>

                    {(activeTab === 'identity' || activeTab === 'ptn') && (
                        <form
                            onSubmit={handleProfileSubmit}
                            encType="multipart/form-data"
                            className="space-y-6"
                        >
                            {activeTab === 'identity' && (
                                <div className="rounded-xl border border-slate-200 bg-white p-6 dark:border-neutral-800 dark:bg-neutral-900">
                                    <div className="mb-5 border-b border-slate-100 pb-4 dark:border-neutral-800">
                                        <h2 className="text-base font-bold text-slate-900 dark:text-white">
                                            Informasi Profil & Akun
                                        </h2>
                                        
                                    </div>

                                    <div className="mb-6 flex flex-col justify-between gap-4 rounded-xl border border-slate-200 bg-[#F8FAFC] p-4 sm:flex-row sm:items-center dark:border-neutral-800 dark:bg-neutral-800/40">
                                        <div className="flex items-center gap-3.5">
                                            <Avatar className="size-12 shrink-0 overflow-hidden rounded-full border border-slate-200 dark:border-neutral-700">
                                                <AvatarImage
                                                    src={
                                                        activeAvatarUrl ??
                                                        undefined
                                                    }
                                                    alt={data.name}
                                                    className="object-cover"
                                                />
                                                <AvatarFallback className="bg-slate-200 text-sm font-bold text-slate-700 dark:bg-neutral-700 dark:text-white">
                                                    {getInitials(
                                                        data.name || user.name,
                                                    )}
                                                </AvatarFallback>
                                            </Avatar>
                                            <div>
                                                <p className="text-sm font-semibold text-slate-900 dark:text-white">
                                                    Foto Profil
                                                </p>
                                                <p className="text-xs text-slate-500">
                                                    Format JPG, PNG, atau WEBP (Maks. 2MB).
                                                </p>
                                            </div>
                                        </div>

                                        <div className="flex flex-wrap items-center gap-2">
                                            <input
                                                ref={fileInputRef}
                                                type="file"
                                                name="avatar"
                                                accept="image/jpeg,image/png,image/webp"
                                                onChange={handleAvatarChange}
                                                className="hidden"
                                                data-test="avatar-input"
                                            />
                                            <Button
                                                type="button"
                                                variant="outline"
                                                size="sm"
                                                onClick={() =>
                                                    fileInputRef.current?.click()
                                                }
                                                className="rounded-lg text-xs"
                                            >
                                                Unggah Foto
                                            </Button>
                                            {(activeAvatarUrl ||
                                                avatarPreview) && (
                                                <Button
                                                    type="button"
                                                    variant="ghost"
                                                    size="sm"
                                                    onClick={handleRemoveAvatar}
                                                    className="rounded-lg text-xs text-rose-600 hover:bg-rose-50 hover:text-rose-700"
                                                >
                                                    Hapus Foto
                                                </Button>
                                            )}
                                        </div>
                                    </div>

                                    {(avatarClientError || errors.avatar) && (
                                        <div className="mb-4 rounded-lg border border-rose-200 bg-rose-50 px-4 py-2.5 text-xs font-medium text-rose-700">
                                            {avatarClientError || errors.avatar}
                                        </div>
                                    )}

                                    <div className="grid gap-5 sm:grid-cols-2">
                                        <div className="grid gap-2">
                                            <Label htmlFor="name">
                                                Nama Lengkap{' '}
                                                <span className="text-rose-500">
                                                    *
                                                </span>
                                            </Label>
                                            <Input
                                                id="name"
                                                name="name"
                                                value={data.name}
                                                onChange={(e) =>
                                                    setData(
                                                        'name',
                                                        e.target.value,
                                                    )
                                                }
                                                required
                                                autoComplete="name"
                                                placeholder="Nama lengkap Anda"
                                                className="rounded-lg"
                                            />
                                            <InputError message={errors.name} />
                                        </div>

                                        <div className="grid gap-2">
                                            <Label htmlFor="username">
                                                Username{' '}
                                                <span className="text-rose-500">
                                                    *
                                                </span>
                                            </Label>
                                            <div className="relative">
                                                <span className="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3 text-sm font-medium text-slate-400">
                                                    @
                                                </span>
                                                <Input
                                                    id="username"
                                                    name="username"
                                                    value={data.username}
                                                    onChange={(e) =>
                                                        setData(
                                                            'username',
                                                            e.target.value
                                                                .toLowerCase()
                                                                .replace(
                                                                    /\s+/g,
                                                                    '_',
                                                                ),
                                                        )
                                                    }
                                                    required
                                                    autoComplete="username"
                                                    placeholder="username"
                                                    className="rounded-lg pl-7"
                                                />
                                            </div>
                                            <InputError
                                                message={errors.username}
                                            />
                                        </div>

                                        <div className="grid gap-2">
                                            <Label htmlFor="email">
                                                Alamat Email{' '}
                                                <span className="text-rose-500">
                                                    *
                                                </span>
                                            </Label>
                                            <Input
                                                id="email"
                                                name="email"
                                                type="email"
                                                value={data.email}
                                                onChange={(e) =>
                                                    setData(
                                                        'email',
                                                        e.target.value,
                                                    )
                                                }
                                                required
                                                autoComplete="email"
                                                placeholder="nama@email.com"
                                                className="rounded-lg"
                                            />
                                            <InputError
                                                message={errors.email}
                                            />
                                        </div>

                                        <div className="grid gap-2">
                                            <Label htmlFor="phone_number">
                                                Nomor WhatsApp / Telepon
                                            </Label>
                                            <Input
                                                id="phone_number"
                                                name="phone_number"
                                                type="tel"
                                                value={data.phone_number}
                                                onChange={(e) =>
                                                    setData(
                                                        'phone_number',
                                                        e.target.value,
                                                    )
                                                }
                                                placeholder="081234567890"
                                                className="rounded-lg"
                                            />
                                            <InputError
                                                message={errors.phone_number}
                                            />
                                        </div>

                                        <div className="grid gap-2 sm:col-span-2">
                                            <div className="flex items-center justify-between">
                                                <Label htmlFor="bio">
                                                    Catatan Target Skor IRT
                                                </Label>
                                                <span className="font-mono text-[11px] tabular-nums text-slate-400">
                                                    {data.bio.length}/500
                                                </span>
                                            </div>
                                            <textarea
                                                id="bio"
                                                name="bio"
                                                rows={2}
                                                maxLength={500}
                                                value={data.bio}
                                                onChange={(e) =>
                                                    setData(
                                                        'bio',
                                                        e.target.value,
                                                    )
                                                }
                                                placeholder="Contoh: Target skor IRT 720+ untuk lolos pilihan pertama."
                                                className="w-full rounded-lg border border-slate-200 bg-transparent px-3 py-2 text-sm text-slate-900 outline-none focus:border-[#2563EB] focus:ring-2 focus:ring-blue-500/20 dark:border-neutral-800 dark:text-white"
                                            />
                                            <InputError message={errors.bio} />
                                        </div>
                                    </div>

                                    {mustVerifyEmail &&
                                        user.email_verified_at === null && (
                                            <div className="mt-4 rounded-lg border border-amber-200 bg-amber-50 p-3.5 text-xs text-amber-800 dark:border-amber-900/50 dark:bg-amber-950/30 dark:text-amber-300">
                                                Alamat email Anda belum diverifikasi.{' '}
                                                <button
                                                    type="button"
                                                    onClick={() =>
                                                        void visit('post', api.auth.verificationNotification, undefined, {
                                                            toastOnSuccess: false,
                                                            onSuccess: () => setVerificationSent(true),
                                                        })
                                                    }
                                                    className="font-semibold underline hover:text-amber-900"
                                                >
                                                    Kirim ulang tautan verifikasi.
                                                </button>
                                                {verificationSent && (
                                                    <p className="mt-1.5 font-semibold text-emerald-600">
                                                        Tautan verifikasi baru telah dikirim ke alamat email Anda.
                                                    </p>
                                                )}
                                            </div>
                                        )}
                                </div>
                            )}

                            {activeTab === 'ptn' && (
                                <div className="rounded-xl border border-slate-200 bg-white p-6 dark:border-neutral-800 dark:bg-neutral-900">
                                    <div className="mb-5 flex flex-col justify-between gap-3 border-b border-slate-100 pb-4 sm:flex-row sm:items-center dark:border-neutral-800">
                                        <div>
                                            <h2 className="text-base font-bold text-slate-900 dark:text-white">
                                                Target PTN & Program Studi
                                            </h2>
                                            
                                        </div>

                                        
                                    </div>

                                    {ruleEval.totalFilled > 0 && (
                                        <div
                                            className={cn(
                                                'mb-5 flex flex-col gap-2 rounded-xl border p-4 text-xs font-medium sm:flex-row sm:items-center sm:justify-between',
                                                ruleEval.isValid
                                                    ? 'border-emerald-200 bg-emerald-50/70 text-emerald-800 dark:border-emerald-900/50 dark:bg-emerald-950/30 dark:text-emerald-300'
                                                    : 'border-amber-200 bg-amber-50/70 text-amber-800 dark:border-amber-900/50 dark:bg-amber-950/30 dark:text-amber-300',
                                            )}
                                        >
                                            <div className="flex items-center gap-2.5 min-w-0">
                                                {ruleEval.isValid ? (
                                                    <CheckCircle2 className="size-4 shrink-0 text-emerald-600 dark:text-emerald-400" />
                                                ) : (
                                                    <AlertCircle className="size-4 shrink-0 text-amber-600 dark:text-amber-400" />
                                                )}
                                                <div className="min-w-0">
                                                    <div className="font-semibold">
                                                        {ruleEval.isValid
                                                            ? 'Kombinasi Sesuai Ketentuan SNBT'
                                                            : 'Perlu Penyesuaian Ketentuan SNBT'}
                                                        <span className="ml-2 font-normal opacity-90">
                                                            ({ruleEval.totalFilled} Pilihan: {ruleEval.countS1} Sarjana [S1], {ruleEval.countD4} D4, {ruleEval.countD3} D3)
                                                        </span>
                                                    </div>
                                                    <p className="mt-0.5 text-[11px] opacity-90">
                                                        {ruleEval.message}
                                                    </p>
                                                </div>
                                            </div>

                                            <span
                                                className={cn(
                                                    'inline-flex shrink-0 self-start sm:self-auto rounded-full px-2.5 py-0.5 text-[10px] font-bold uppercase tracking-wider',
                                                    ruleEval.isValid
                                                        ? 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/60 dark:text-emerald-200'
                                                        : 'bg-amber-100 text-amber-800 dark:bg-amber-900/60 dark:text-amber-200',
                                                )}
                                            >
                                                {ruleEval.isValid ? 'Sesuai' : 'Perlu Revisi'}
                                            </span>
                                        </div>
                                    )}

                                    <div className="grid gap-5">
                                        {[
                                            {
                                                index: 1 as const,
                                                label: 'Pilihan 1',
                                                
                                                ptnKey: 'target_ptn' as const,
                                                majorKey: 'target_major' as const,
                                                jenjangKey: 'target_jenjang' as const,
                                                ptnError: errors.target_ptn,
                                                majorError: errors.target_major,
                                                accentColor: 'text-[#2563EB]',
                                            },
                                            {
                                                index: 2 as const,
                                                label: 'Pilihan 2',
                                                ptnKey: 'target_ptn_2' as const,
                                                majorKey: 'target_major_2' as const,
                                                jenjangKey: 'target_jenjang_2' as const,
                                                ptnError: errors.target_ptn_2,
                                                majorError: errors.target_major_2,
                                                accentColor: 'text-slate-700 dark:text-slate-300',
                                            },
                                            {
                                                index: 3 as const,
                                                label: 'Pilihan 3',
                                                ptnKey: 'target_ptn_3' as const,
                                                majorKey: 'target_major_3' as const,
                                                jenjangKey: 'target_jenjang_3' as const,
                                                ptnError: errors.target_ptn_3,
                                                majorError: errors.target_major_3,
                                                accentColor: 'text-slate-700 dark:text-slate-300',
                                            },
                                            {
                                                index: 4 as const,
                                                label: 'Pilihan 4',
                                                ptnKey: 'target_ptn_4' as const,
                                                majorKey: 'target_major_4' as const,
                                                jenjangKey: 'target_jenjang_4' as const,
                                                ptnError: errors.target_ptn_4,
                                                majorError: errors.target_major_4,
                                                accentColor: 'text-slate-700 dark:text-slate-300',
                                            },
                                        ].map((cfg) => {
                                            const ptnVal = data[cfg.ptnKey] as string;
                                            const majorVal = data[cfg.majorKey] as string;
                                            const jenjangVal = data[cfg.jenjangKey] as string;

                                            return (
                                                <div
                                                    key={cfg.index}
                                                    className="rounded-xl border border-slate-200 bg-[#F8FAFC] p-5 dark:border-neutral-800 dark:bg-neutral-800/30"
                                                >
                                                    <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
                                                        <div className="flex items-center gap-2.5">
                                                            <div>
                                                                <div className="flex items-center gap-2">
                                                                    <span
                                                                        className={cn(
                                                                            'text-xs font-bold tracking-wider uppercase',
                                                                            cfg.accentColor,
                                                                        )}
                                                                    >
                                                                        {cfg.label}
                                                                    </span>
                                                                    {jenjangVal && (
                                                                        <span
                                                                            className={cn(
                                                                                'rounded-md border px-2 py-0.5 text-[10px] font-bold uppercase',
                                                                                jenjangVal === 'S1'
                                                                                    ? 'border-blue-200 bg-blue-50 text-blue-700 dark:border-blue-900/50 dark:bg-blue-950/40 dark:text-blue-300'
                                                                                    : jenjangVal === 'D4'
                                                                                      ? 'border-indigo-200 bg-indigo-50 text-indigo-700 dark:border-indigo-900/50 dark:bg-indigo-950/40 dark:text-indigo-300'
                                                                                      : 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-900/50 dark:bg-emerald-950/40 dark:text-emerald-300',
                                                                            )}
                                                                        >
                                                                            {jenjangVal === 'S1'
                                                                                ? 'Sarjana (S1)'
                                                                                : jenjangVal === 'D4'
                                                                                  ? 'Sarjana Terapan (D4)'
                                                                                  : 'Diploma Tiga (D3)'}
                                                                        </span>
                                                                    )}
                                                                </div>
                                                                
                                                            </div>
                                                        </div>

                                                        <div className="flex items-center gap-3">
                                                            {cfg.index > 1 && data.target_ptn && (
                                                                <button
                                                                    type="button"
                                                                    onClick={() =>
                                                                        handlePtnChange(
                                                                            cfg.index,
                                                                            data.target_ptn,
                                                                        )
                                                                    }
                                                                    className="text-xs font-semibold text-[#2563EB] hover:underline"
                                                                >
                                                                    Samakan PTN dengan Pilihan 1
                                                                </button>
                                                            )}
                                                            {(ptnVal || majorVal) && (
                                                                <button
                                                                    type="button"
                                                                    onClick={() =>
                                                                        handleClearChoice(
                                                                            cfg.index,
                                                                        )
                                                                    }
                                                                    className="text-xs font-medium text-rose-600 hover:underline"
                                                                >
                                                                    Kosongkan
                                                                </button>
                                                            )}
                                                        </div>
                                                    </div>

                                                    <div className="grid gap-4 sm:grid-cols-2">
                                                        <div className="grid min-w-0 gap-2">
                                                            <Label htmlFor={cfg.ptnKey}>
                                                                PTN Tujuan Pilihan {cfg.index}
                                                            </Label>
                                                            <PtnSelectDropdown
                                                                id={cfg.ptnKey}
                                                                name={cfg.ptnKey}
                                                                value={ptnVal}
                                                                onChange={(val) =>
                                                                    handlePtnChange(
                                                                        cfg.index,
                                                                        val,
                                                                    )
                                                                }
                                                                options={ptnOptions}
                                                                placeholder={`Pilih PTN Pilihan ${cfg.index}...`}
                                                            />
                                                            <InputError
                                                                message={cfg.ptnError}
                                                            />
                                                        </div>

                                                        <div className="grid min-w-0 gap-2">
                                                            <Label htmlFor={cfg.majorKey}>
                                                                Program Studi Pilihan {cfg.index}
                                                            </Label>
                                                            <ProdiSelectDropdown
                                                                id={cfg.majorKey}
                                                                name={cfg.majorKey}
                                                                value={majorVal}
                                                                onChange={(val, jenjang) =>
                                                                    handleProdiChange(
                                                                        cfg.index,
                                                                        val,
                                                                        jenjang,
                                                                    )
                                                                }
                                                                selectedPtnName={ptnVal}
                                                                ptnOptions={ptnOptions}
                                                                placeholder={
                                                                    ptnVal
                                                                        ? `Pilih Program Studi Pilihan ${cfg.index}...`
                                                                        : 'Pilih PTN terlebih dahulu...'
                                                                }
                                                            />
                                                            <InputError
                                                                message={cfg.majorError}
                                                            />
                                                        </div>
                                                    </div>
                                                </div>
                                            );
                                        })}
                                    </div>
                                </div>
                            )}

                            <div className="flex flex-wrap items-center justify-between gap-4 rounded-xl border border-slate-200 bg-white px-6 py-4 dark:border-neutral-800 dark:bg-neutral-900">
                                <div className="text-xs text-slate-500">
                                    {recentlySuccessful ||
                                    status === 'profile-updated' ? (
                                        <span className="font-semibold text-emerald-600 dark:text-emerald-400">
                                            Perubahan berhasil disimpan.
                                        </span>
                                    ) : (
                                        <span>
                                            Perubahan akan langsung diterapkan pada simulasi rasionalisasi PTN Anda.
                                        </span>
                                    )}
                                </div>

                                <Button
                                    type="submit"
                                    disabled={processing}
                                    data-test="update-profile-button"
                                    className="rounded-lg bg-[#2563EB] px-5 text-white hover:bg-[#1D4ED8]"
                                >
                                    {processing
                                        ? 'Menyimpan...'
                                        : 'Simpan Perubahan'}
                                </Button>
                            </div>
                        </form>
                    )}

                    {activeTab === 'security' && (
                        <div className="space-y-6">
                            <div className="rounded-xl border border-slate-200 bg-white p-6 dark:border-neutral-800 dark:bg-neutral-900">
                                <div className="mb-5 border-b border-slate-100 pb-4 dark:border-neutral-800">
                                    <h2 className="text-base font-bold text-slate-900 dark:text-white">
                                        Ubah Password
                                    </h2>
                                    <p className="mt-0.5 text-xs text-slate-500">
                                        Gunakan kombinasi password minimal 8 karakter untuk menjaga keamanan akun.
                                    </p>
                                </div>

                                <Form
                                    action={api.settings.password}
                                    method="put"
                                    resetOnError={[
                                        'password',
                                        'password_confirmation',
                                        'current_password',
                                    ]}
                                    resetOnSuccess
                                    onError={(formErrors) => {
                                        if (formErrors.password) {
                                            passwordInput.current?.focus();
                                        }
                                        if (formErrors.current_password) {
                                            currentPasswordInput.current?.focus();
                                        }
                                    }}
                                    className="space-y-5"
                                >
                                    {({
                                        errors: pwErrors,
                                        processing: pwProcessing,
                                        recentlySuccessful: pwSaved,
                                    }) => (
                                        <>
                                            <div className="grid gap-5 sm:grid-cols-3">
                                                <div className="grid gap-2">
                                                    <Label htmlFor="current_password">
                                                        Password Saat Ini
                                                    </Label>
                                                    <PasswordInput
                                                        id="current_password"
                                                        ref={
                                                            currentPasswordInput
                                                        }
                                                        name="current_password"
                                                        className="rounded-lg"
                                                        autoComplete="current-password"
                                                        placeholder="Password lama"
                                                    />
                                                    <InputError
                                                        message={
                                                            pwErrors.current_password
                                                        }
                                                    />
                                                </div>

                                                <div className="grid gap-2">
                                                    <Label htmlFor="password">
                                                        Password Baru
                                                    </Label>
                                                    <PasswordInput
                                                        id="password"
                                                        ref={passwordInput}
                                                        name="password"
                                                        className="rounded-lg"
                                                        autoComplete="new-password"
                                                        placeholder="Minimal 8 karakter"
                                                        passwordrules={
                                                            passwordRules
                                                        }
                                                    />
                                                    <InputError
                                                        message={
                                                            pwErrors.password
                                                        }
                                                    />
                                                </div>

                                                <div className="grid gap-2">
                                                    <Label htmlFor="password_confirmation">
                                                        Konfirmasi Password Baru
                                                    </Label>
                                                    <PasswordInput
                                                        id="password_confirmation"
                                                        name="password_confirmation"
                                                        className="rounded-lg"
                                                        autoComplete="new-password"
                                                        placeholder="Ulangi password baru"
                                                        passwordrules={
                                                            passwordRules
                                                        }
                                                    />
                                                    <InputError
                                                        message={
                                                            pwErrors.password_confirmation
                                                        }
                                                    />
                                                </div>
                                            </div>

                                            <div className="flex items-center justify-between border-t border-slate-100 pt-4 dark:border-neutral-800">
                                                <div className="text-xs text-slate-500">
                                                    {pwSaved ? (
                                                        <span className="font-semibold text-emerald-600">
                                                            Password berhasil diperbarui.
                                                        </span>
                                                    ) : (
                                                        <span>
                                                            Pastikan password baru mudah diingat namun sulit ditebak.
                                                        </span>
                                                    )}
                                                </div>
                                                <Button
                                                    type="submit"
                                                    disabled={pwProcessing}
                                                    data-test="update-password-button"
                                                    className="rounded-lg bg-[#2563EB] text-white hover:bg-[#1D4ED8]"
                                                >
                                                    {pwProcessing
                                                        ? 'Memperbarui...'
                                                        : 'Perbarui Password'}
                                                </Button>
                                            </div>
                                        </>
                                    )}
                                </Form>
                            </div>

                            <div className="rounded-xl border border-slate-200 bg-white p-6 dark:border-neutral-800 dark:bg-neutral-900">
                                <DeleteUser />
                            </div>
                        </div>
                    )}
                </div>
            </div>
        </>
    );
}

