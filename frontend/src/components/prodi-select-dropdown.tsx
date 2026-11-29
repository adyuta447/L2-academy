'use client';

import {
    Check,
    ChevronDown,
    Search,
    X,
} from 'lucide-react';
import {
    type KeyboardEvent,
    useEffect,
    useMemo,
    useRef,
    useState,
} from 'react';
import { cn } from '@/lib/utils';
import type { PtnOption } from './ptn-select-dropdown';

export interface ProgramStudiOption {
    id?: number;
    ptn_id?: number;
    id_ptn?: number;
    id_prodi?: number;
    kode_prodi?: string;
    nama: string;
    jenjang?: string | null;
    kode_portofolio?: number;
    nama_portofolio?: string | null;
    is_new?: boolean;
}

interface ProdiSelectDropdownProps {
    id?: string;
    name?: string;
    value: string;
    onChange: (value: string, jenjang?: string | null) => void;
    selectedPtnName?: string;
    ptnOptions?: PtnOption[];
    placeholder?: string;
    disabled?: boolean;
    className?: string;
}

type JenjangFilter = 'all' | 'S1' | 'vokasi';

export default function ProdiSelectDropdown({
    id,
    name,
    value,
    onChange,
    selectedPtnName = '',
    ptnOptions = [],
    placeholder = 'Pilih Program Studi...',
    disabled = false,
    className,
}: ProdiSelectDropdownProps) {
    const [isOpen, setIsOpen] = useState(false);
    const [searchQuery, setSearchQuery] = useState('');
    const [selectedJenjang, setSelectedJenjang] = useState<JenjangFilter>('all');
    const [highlightedIndex, setHighlightedIndex] = useState<number>(-1);

    const containerRef = useRef<HTMLDivElement>(null);
    const searchInputRef = useRef<HTMLInputElement>(null);
    const listRef = useRef<HTMLDivElement>(null);

    const normalize = (str: string) =>
        str
            .toLowerCase()
            .replace(/[()\-]/g, ' ')
            .replace(/\s+/g, ' ')
            .trim();

    const hasSelectedPtn = Boolean(
        selectedPtnName && selectedPtnName.trim() !== '',
    );
    const isSelectDisabled = disabled || !hasSelectedPtn;

    const currentPtn = useMemo(() => {
        if (!hasSelectedPtn || !ptnOptions.length) {
            return null;
        }
        const normSelected = normalize(selectedPtnName);
        return ptnOptions.find((p) => {
            const normP = normalize(p.nama);
            return (
                normP === normSelected ||
                normP.includes(normSelected) ||
                normSelected.includes(normP)
            );
        });
    }, [hasSelectedPtn, selectedPtnName, ptnOptions]);

    const availableProdis = useMemo<ProgramStudiOption[]>(() => {
        if (!hasSelectedPtn || !currentPtn) {
            return [];
        }
        return currentPtn.program_studis || [];
    }, [hasSelectedPtn, currentPtn]);

    const s1Count = useMemo(
        () =>
            availableProdis.filter((p) => p.jenjang?.toUpperCase() === 'S1')
                .length,
        [availableProdis],
    );

    const vokasiCount = useMemo(
        () =>
            availableProdis.filter((p) => {
                const j = p.jenjang?.toUpperCase() || '';
                return j === 'D3' || j === 'D4' || j.includes('VOKASI');
            }).length,
        [availableProdis],
    );

    const filteredOptions = useMemo(() => {
        let list = availableProdis;

        if (selectedJenjang === 'S1') {
            list = list.filter((p) => p.jenjang?.toUpperCase() === 'S1');
        } else if (selectedJenjang === 'vokasi') {
            list = list.filter((p) => {
                const j = p.jenjang?.toUpperCase() || '';
                return j === 'D3' || j === 'D4' || j.includes('VOKASI');
            });
        }

        if (!searchQuery.trim()) {
            return list;
        }

        const q = normalize(searchQuery);
        return list.filter((item) => {
            const nameNorm = normalize(item.nama);
            const jenjangNorm = item.jenjang ? normalize(item.jenjang) : '';
            const codeNorm = item.kode_prodi ? normalize(item.kode_prodi) : '';

            return (
                nameNorm.includes(q) ||
                jenjangNorm.includes(q) ||
                codeNorm.includes(q)
            );
        });
    }, [availableProdis, searchQuery, selectedJenjang]);

    const selectedProdi = useMemo(() => {
        if (!value || !hasSelectedPtn) {
            return null;
        }
        const exact = availableProdis.find(
            (p) => p.nama.toLowerCase() === value.toLowerCase(),
        );
        if (exact) {
            return exact;
        }
        const normVal = normalize(value);
        return (
            availableProdis.find((p) => normalize(p.nama) === normVal) || {
                nama: value,
                jenjang: null,
            }
        );
    }, [value, hasSelectedPtn, availableProdis]);

    useEffect(() => {
        const handleClickOutside = (event: MouseEvent) => {
            if (
                containerRef.current &&
                !containerRef.current.contains(event.target as Node)
            ) {
                setIsOpen(false);
            }
        };

        if (isOpen) {
            document.addEventListener('mousedown', handleClickOutside);
            setTimeout(() => {
                searchInputRef.current?.focus();
            }, 50);
        }

        return () => {
            document.removeEventListener('mousedown', handleClickOutside);
        };
    }, [isOpen]);

    useEffect(() => {
        setHighlightedIndex(-1);
    }, [searchQuery, selectedJenjang]);

    const handleSelect = (prodiName: string, prodiJenjang?: string | null) => {
        onChange(prodiName, prodiJenjang);
        setIsOpen(false);
        setSearchQuery('');
    };

    const handleClear = (e: React.MouseEvent) => {
        e.stopPropagation();
        onChange('', null);
        setSearchQuery('');
    };

    const handleKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
        if (isSelectDisabled) {
            return;
        }

        if (!isOpen) {
            if (e.key === 'Enter' || e.key === ' ' || e.key === 'ArrowDown') {
                e.preventDefault();
                setIsOpen(true);
            }
            return;
        }

        if (e.key === 'Escape') {
            e.preventDefault();
            setIsOpen(false);
        } else if (e.key === 'ArrowDown') {
            e.preventDefault();
            setHighlightedIndex((prev) =>
                prev < filteredOptions.length - 1 ? prev + 1 : 0,
            );
        } else if (e.key === 'ArrowUp') {
            e.preventDefault();
            setHighlightedIndex((prev) =>
                prev > 0 ? prev - 1 : filteredOptions.length - 1,
            );
        } else if (e.key === 'Enter' && highlightedIndex >= 0) {
            e.preventDefault();
            const option = filteredOptions[highlightedIndex];
            if (option) {
                handleSelect(option.nama, option.jenjang);
            }
        }
    };

    return (
        <div
            ref={containerRef}
            className={cn('relative w-full min-w-0', className)}
            onKeyDown={handleKeyDown}
        >
            {name && <input type="hidden" name={name} value={value} id={id} />}

            <button
                type="button"
                disabled={isSelectDisabled}
                onClick={() => {
                    if (!isSelectDisabled) {
                        setIsOpen((prev) => !prev);
                    }
                }}
                className={cn(
                    'flex h-11 w-full min-w-0 items-center justify-between gap-2 rounded-xl border px-3.5 py-2 text-left text-sm transition-all focus:outline-hidden',
                    !hasSelectedPtn
                        ? 'cursor-not-allowed border-dashed border-slate-200 bg-slate-50/80 text-slate-400 dark:border-neutral-800 dark:bg-neutral-900/40 dark:text-neutral-500'
                        : isSelectDisabled
                          ? 'cursor-not-allowed opacity-60 border-slate-200 bg-slate-50 dark:border-neutral-800 dark:bg-neutral-900'
                          : 'border-slate-200 bg-white hover:border-slate-300 dark:border-neutral-800 dark:bg-neutral-900 dark:hover:border-neutral-700',
                    isOpen &&
                        'border-[#2563EB] ring-2 ring-blue-500/20 dark:border-[#2563EB]',
                )}
                aria-haspopup="listbox"
                aria-expanded={isOpen}
                title={!hasSelectedPtn ? 'Pilih PTN terlebih dahulu' : undefined}
            >
                <div className="flex min-w-0 flex-1 items-center gap-2 overflow-hidden">
                    {selectedProdi ? (
                        <div className="flex min-w-0 flex-1 items-center gap-2 overflow-hidden">
                            <span className="min-w-0 flex-1 truncate font-semibold text-slate-900 dark:text-white">
                                {selectedProdi.nama}
                            </span>
                            {selectedProdi.jenjang && (
                                <span
                                    className={cn(
                                        'shrink-0 rounded-md px-2 py-0.5 text-[11px] font-bold',
                                        selectedProdi.jenjang === 'S1'
                                            ? 'bg-blue-50 text-blue-700 dark:bg-blue-950/60 dark:text-blue-300'
                                            : 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300',
                                    )}
                                >
                                    {selectedProdi.jenjang}
                                </span>
                            )}
                        </div>
                    ) : (
                        <span className="min-w-0 truncate text-slate-400 dark:text-neutral-500">
                            {!hasSelectedPtn
                                ? 'Pilih PTN terlebih dahulu...'
                                : placeholder || 'Pilih Program Studi...'}
                        </span>
                    )}
                </div>

                <div className="flex shrink-0 items-center gap-1.5">
                    {value && !isSelectDisabled && (
                        <span
                            role="button"
                            tabIndex={0}
                            onClick={handleClear}
                            onKeyDown={(e) => {
                                if (e.key === 'Enter' || e.key === ' ') {
                                    handleClear(
                                        e as unknown as React.MouseEvent,
                                    );
                                }
                            }}
                            className="flex size-5 items-center justify-center rounded-full text-slate-400 hover:bg-slate-100 hover:text-slate-600 dark:text-neutral-500 dark:hover:bg-neutral-800 dark:hover:text-slate-200"
                            title="Hapus pilihan"
                        >
                            <X className="size-3.5" />
                        </span>
                    )}
                    <ChevronDown
                        className={cn(
                            'size-4 text-slate-400 transition-transform duration-200 dark:text-neutral-500',
                            isOpen && 'rotate-180',
                        )}
                    />
                </div>
            </button>

            {isOpen && hasSelectedPtn && (
                <div className="absolute z-50 mt-1.5 w-full overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xl duration-100 animate-in fade-in-0 zoom-in-95 dark:border-neutral-800 dark:bg-neutral-900">
                    <div className="border-b border-slate-100 bg-slate-50/80 px-4 py-2.5 dark:border-neutral-800/80 dark:bg-neutral-800/40">
                        {currentPtn ? (
                            <div className="flex items-center justify-between text-xs">
                                <span className="truncate font-semibold text-slate-700 dark:text-slate-200">
                                    {currentPtn.nama}
                                </span>
                                <span className="shrink-0 rounded-full bg-blue-50 px-2 py-0.5 text-[11px] font-bold text-[#2563EB] dark:bg-blue-950/60 dark:text-blue-300">
                                    {availableProdis.length} Prodi
                                </span>
                            </div>
                        ) : (
                            <div className="truncate text-[11px] text-amber-600 dark:text-amber-400">
                                PTN terpilih: {selectedPtnName}
                            </div>
                        )}
                    </div>

                    <div className="border-b border-slate-100 p-3 dark:border-neutral-800">
                        <div className="relative">
                            <Search className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-slate-400 dark:text-neutral-500" />
                            <input
                                ref={searchInputRef}
                                type="text"
                                value={searchQuery}
                                onChange={(e) => setSearchQuery(e.target.value)}
                                placeholder="Cari nama program studi atau jenjang..."
                                className="h-9 w-full rounded-xl border border-slate-200 bg-slate-50/50 pl-9 pr-3 text-xs text-slate-900 placeholder:text-slate-400 focus:border-[#2563EB] focus:bg-white focus:outline-hidden dark:border-neutral-800 dark:bg-neutral-800/50 dark:text-white dark:placeholder:text-neutral-500 dark:focus:bg-neutral-900"
                            />
                        </div>

                        {availableProdis.length > 0 && (
                            <div className="mt-2.5 flex items-center gap-1.5">
                                <button
                                    type="button"
                                    onClick={() => setSelectedJenjang('all')}
                                    className={cn(
                                        'rounded-lg px-2.5 py-1 text-[11px] font-medium transition-colors',
                                        selectedJenjang === 'all'
                                            ? 'bg-[#2563EB] font-bold text-white'
                                            : 'bg-slate-100 text-slate-600 hover:bg-slate-200 dark:bg-neutral-800 dark:text-slate-300',
                                    )}
                                >
                                    Semua ({availableProdis.length})
                                </button>
                                <button
                                    type="button"
                                    onClick={() => setSelectedJenjang('S1')}
                                    className={cn(
                                        'rounded-lg px-2.5 py-1 text-[11px] font-medium transition-colors',
                                        selectedJenjang === 'S1'
                                            ? 'bg-[#2563EB] font-bold text-white'
                                            : 'bg-slate-100 text-slate-600 hover:bg-slate-200 dark:bg-neutral-800 dark:text-slate-300',
                                    )}
                                >
                                    Sarjana S1 ({s1Count})
                                </button>
                                {vokasiCount > 0 && (
                                    <button
                                        type="button"
                                        onClick={() =>
                                            setSelectedJenjang('vokasi')
                                        }
                                        className={cn(
                                            'rounded-lg px-2.5 py-1 text-[11px] font-medium transition-colors',
                                            selectedJenjang === 'vokasi'
                                                ? 'bg-[#2563EB] font-bold text-white'
                                                : 'bg-slate-100 text-slate-600 hover:bg-slate-200 dark:bg-neutral-800 dark:text-slate-300',
                                        )}
                                    >
                                        Vokasi ({vokasiCount})
                                    </button>
                                )}
                            </div>
                        )}
                    </div>

                    <div
                        ref={listRef}
                        className="max-h-64 divide-y divide-slate-50 overflow-y-auto p-1.5 focus:outline-hidden dark:divide-neutral-800/60"
                        role="listbox"
                    >
                        {searchQuery.trim() && (
                            <div
                                role="option"
                                aria-selected={false}
                                onClick={() =>
                                    handleSelect(
                                        searchQuery.trim().toUpperCase(),
                                    )
                                }
                                className="mb-1 flex cursor-pointer items-center justify-between gap-2 rounded-xl border border-dashed border-blue-200 bg-blue-50/50 p-2.5 text-xs text-[#2563EB] hover:bg-blue-100/60 dark:border-blue-900/60 dark:bg-blue-950/30"
                            >
                                <span className="truncate font-medium">
                                    Gunakan manual: &ldquo;
                                    {searchQuery.trim().toUpperCase()}&quot;
                                </span>
                                <span className="shrink-0 text-[10px] font-bold tracking-wider uppercase">
                                    Pilih Custom →
                                </span>
                            </div>
                        )}

                        {filteredOptions.length > 0 ? (
                            filteredOptions.map((prodi, idx) => {
                                const isSelected =
                                    value.toLowerCase() ===
                                    prodi.nama.toLowerCase();
                                const isHighlighted = idx === highlightedIndex;

                                return (
                                    <div
                                        key={`${prodi.id_prodi || prodi.nama}-${idx}`}
                                        role="option"
                                        aria-selected={isSelected}
                                        onClick={() =>
                                            handleSelect(prodi.nama, prodi.jenjang)
                                        }
                                        onMouseEnter={() =>
                                            setHighlightedIndex(idx)
                                        }
                                        className={cn(
                                            'flex cursor-pointer items-center justify-between gap-3 rounded-xl p-2.5 text-xs transition-colors',
                                            isHighlighted &&
                                                'bg-slate-100 dark:bg-neutral-800',
                                            isSelected &&
                                                'bg-blue-50 font-bold text-[#2563EB] dark:bg-blue-950/40',
                                        )}
                                    >
                                        <div className="flex min-w-0 flex-1 items-center gap-2">
                                            <span
                                                className={cn(
                                                    'shrink-0 rounded-md px-1.5 py-0.5 font-mono text-[10px] font-bold',
                                                    prodi.jenjang === 'S1'
                                                        ? 'bg-blue-100 text-blue-800 dark:bg-blue-900/70 dark:text-blue-200'
                                                        : 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/70 dark:text-emerald-200',
                                                )}
                                            >
                                                {prodi.jenjang || 'S1'}
                                            </span>
                                            <span className="truncate text-slate-800 dark:text-slate-100">
                                                {prodi.nama}
                                            </span>
                                            {prodi.kode_portofolio ? (
                                                <span className="hidden items-center rounded bg-amber-50 px-1.5 py-0.5 text-[9px] font-medium text-amber-700 sm:inline-flex dark:bg-amber-950/40 dark:text-amber-300">
                                                    Portofolio
                                                </span>
                                            ) : null}
                                        </div>

                                        {isSelected && (
                                            <Check className="size-4 shrink-0 text-[#2563EB]" />
                                        )}
                                    </div>
                                );
                            })
                        ) : (
                            <div className="p-6 text-center text-xs text-slate-500">
                                {availableProdis.length === 0 ? (
                                    <span>
                                        Tidak ada data prodi resmi SNBT untuk
                                        PTN ini. Anda dapat mengetik pilihan
                                        jurusan manual pada kolom pencarian di
                                        atas.
                                    </span>
                                ) : (
                                    <span>
                                        Tidak ada program studi yang cocok
                                        dengan &quot;{searchQuery}&quot;.
                                    </span>
                                )}
                            </div>
                        )}
                    </div>
                </div>
            )}
        </div>
    );
}
