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
import { Badge } from '@/components/ui/badge';
import { cn } from '@/lib/utils';

export interface PtnOption {
    id?: number;
    id_ptn?: number;
    kode_ptn?: string;
    nama: string;
    nama_prov1?: string | null;
    nama_kota?: string | null;
    is_akademik?: boolean;
    is_vokasi?: boolean;
    is_ptnbh?: boolean;
    is_ptkin?: boolean;
    program_studis?: Array<{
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
    }>;
}

interface PtnSelectDropdownProps {
    id?: string;
    name?: string;
    value: string;
    onChange: (value: string) => void;
    options: PtnOption[];
    placeholder?: string;
    disabled?: boolean;
    className?: string;
}

type FilterCategory = 'all' | 'ptnbh' | 'akademik' | 'vokasi' | 'ptkin';

export default function PtnSelectDropdown({
    id,
    name,
    value,
    onChange,
    options,
    placeholder = 'Pilih PTN Tujuan...',
    disabled = false,
    className,
}: PtnSelectDropdownProps) {
    const [isOpen, setIsOpen] = useState(false);
    const [searchQuery, setSearchQuery] = useState('');
    const [selectedCategory, setSelectedCategory] =
        useState<FilterCategory>('all');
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

    const selectedPtn = useMemo(() => {
        if (!value) {
            return null;
        }

        const exactMatch = options.find(
            (o) => o.nama.toLowerCase() === value.toLowerCase(),
        );
        if (exactMatch) {
            return exactMatch;
        }

        const normVal = normalize(value);
        const fuzzyMatch = options.find((o) => {
            const normName = normalize(o.nama);
            return normName.includes(normVal) || normVal.includes(normName);
        });

        if (fuzzyMatch) {
            return fuzzyMatch;
        }

        return {
            nama: value,
            nama_prov1: null,
            is_akademik: false,
        } as PtnOption;
    }, [value, options]);

    const filteredOptions = useMemo(() => {
        let list = options;

        if (selectedCategory === 'ptnbh') {
            list = list.filter((o) => o.is_ptnbh);
        } else if (selectedCategory === 'vokasi') {
            list = list.filter((o) => o.is_vokasi);
        } else if (selectedCategory === 'ptkin') {
            list = list.filter((o) => o.is_ptkin);
        } else if (selectedCategory === 'akademik') {
            list = list.filter((o) => o.is_akademik && !o.is_vokasi);
        }

        if (!searchQuery.trim()) {
            return list;
        }

        const q = normalize(searchQuery);
        return list.filter((item) => {
            const nameNorm = normalize(item.nama);
            const provNorm = item.nama_prov1 ? normalize(item.nama_prov1) : '';
            const kotaNorm = item.nama_kota ? normalize(item.nama_kota) : '';
            const codeNorm = item.kode_ptn ? normalize(item.kode_ptn) : '';

            return (
                nameNorm.includes(q) ||
                provNorm.includes(q) ||
                kotaNorm.includes(q) ||
                codeNorm.includes(q)
            );
        });
    }, [options, searchQuery, selectedCategory]);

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
    }, [searchQuery, selectedCategory]);

    const handleSelect = (ptnName: string) => {
        onChange(ptnName);
        setIsOpen(false);
        setSearchQuery('');
    };

    const handleClear = (e: React.MouseEvent) => {
        e.stopPropagation();
        onChange('');
        setSearchQuery('');
    };

    const handleKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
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
                handleSelect(option.nama);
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
                disabled={disabled}
                onClick={() => setIsOpen((prev) => !prev)}
                className={cn(
                    'flex h-11 w-full min-w-0 items-center justify-between gap-2 rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-left text-sm transition-all focus:outline-hidden',
                    'hover:border-slate-300 dark:border-neutral-800 dark:bg-neutral-900 dark:hover:border-neutral-700',
                    isOpen &&
                        'border-[#2563EB] ring-2 ring-blue-500/20 dark:border-[#2563EB]',
                    disabled && 'cursor-not-allowed opacity-60',
                )}
                aria-haspopup="listbox"
                aria-expanded={isOpen}
            >
                <div className="flex min-w-0 flex-1 items-center gap-2 overflow-hidden">
                    {selectedPtn ? (
                        <div className="flex min-w-0 flex-1 items-center gap-2 overflow-hidden">
                            <span className="min-w-0 flex-1 truncate font-semibold text-slate-900 dark:text-white">
                                {selectedPtn.nama}
                            </span>
                            {selectedPtn.nama_prov1 && (
                                <span className="hidden shrink-0 rounded-md bg-slate-100 px-2 py-0.5 text-[11px] font-medium text-slate-600 md:inline-block dark:bg-neutral-800 dark:text-slate-300">
                                    {selectedPtn.nama_prov1}
                                </span>
                            )}
                        </div>
                    ) : (
                        <span className="min-w-0 truncate text-slate-400 dark:text-neutral-500">
                            {placeholder}
                        </span>
                    )}
                </div>

                <div className="flex shrink-0 items-center gap-1.5 pl-1">
                    {value && !disabled && (
                        <span
                            role="button"
                            tabIndex={0}
                            onClick={handleClear}
                            onKeyDown={(e) => {
                                if (e.key === 'Enter' || e.key === ' ') {
                                    e.stopPropagation();
                                    onChange('');
                                }
                            }}
                            title="Hapus Pilihan"
                            className="flex size-5 items-center justify-center rounded-full text-slate-400 transition hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-neutral-800 dark:hover:text-slate-200"
                        >
                            <X className="size-3.5" />
                        </span>
                    )}
                    <ChevronDown
                        className={cn(
                            'size-4 text-slate-400 transition-transform duration-200',
                            isOpen && 'rotate-180 text-slate-700 dark:text-white',
                        )}
                    />
                </div>
            </button>

            {isOpen && (
                <div
                    className={cn(
                        'absolute top-full z-50 mt-1.5 w-full min-w-[280px] sm:min-w-[420px] rounded-2xl border border-slate-200 bg-white p-2.5 shadow-xl transition-all',
                        'dark:border-neutral-800 dark:bg-neutral-900',
                    )}
                >
                    <div className="relative mb-2">
                        <Search className="pointer-events-none absolute top-2.5 left-3 size-4 text-slate-400" />
                        <input
                            ref={searchInputRef}
                            type="text"
                            value={searchQuery}
                            onChange={(e) => setSearchQuery(e.target.value)}
                            placeholder="Cari nama PTN, provinsi, atau kota..."
                            className="h-9 w-full rounded-xl border border-slate-200 bg-[#F8FAFC] pr-8 pl-9 text-xs text-slate-900 shadow-2xs outline-none transition focus:border-[#2563EB] focus:bg-white focus:ring-2 focus:ring-blue-500/20 dark:border-neutral-800 dark:bg-neutral-800/60 dark:text-white dark:focus:bg-neutral-900"
                        />
                        {searchQuery && (
                            <button
                                type="button"
                                onClick={() => setSearchQuery('')}
                                className="absolute top-2.5 right-2.5 flex size-4 items-center justify-center text-slate-400 hover:text-slate-600 dark:hover:text-white"
                            >
                                <X className="size-3.5" />
                            </button>
                        )}
                    </div>

                    <div className="mb-2 flex flex-wrap items-center gap-1 border-b border-slate-100 pb-2 dark:border-neutral-800">
                        {[
                            { id: 'all', label: 'Semua PTN' },
                            { id: 'ptnbh', label: 'PTN-BH' },
                            { id: 'akademik', label: 'Akademik' },
                            { id: 'vokasi', label: 'Vokasi' },
                            { id: 'ptkin', label: 'PTKIN / UIN' },
                        ].map((cat) => (
                            <button
                                key={cat.id}
                                type="button"
                                onClick={() =>
                                    setSelectedCategory(
                                        cat.id as FilterCategory,
                                    )
                                }
                                className={cn(
                                    'rounded-lg px-2.5 py-1 text-[11px] font-semibold transition-all',
                                    selectedCategory === cat.id
                                        ? 'bg-[#2563EB] text-white shadow-xs'
                                        : 'bg-slate-100 text-slate-600 hover:bg-slate-200 dark:bg-neutral-800 dark:text-slate-300 dark:hover:bg-neutral-700',
                                )}
                            >
                                {cat.label}
                            </button>
                        ))}
                        <span className="ml-auto text-[10px] font-medium text-slate-400">
                            {filteredOptions.length} PTN
                        </span>
                    </div>

                    <div
                        ref={listRef}
                        role="listbox"
                        className="max-h-64 space-y-1 overflow-y-auto pr-1"
                    >
                        {filteredOptions.length === 0 ? (
                            <div className="py-8 text-center text-xs text-slate-400 dark:text-neutral-500">
                                Tidak ada PTN yang sesuai dengan pencarian &ldquo;
                                {searchQuery}&rdquo;.
                            </div>
                        ) : (
                            filteredOptions.map((item, index) => {
                                const isSelected =
                                    value.toLowerCase() ===
                                    item.nama.toLowerCase();
                                const isHighlighted =
                                    index === highlightedIndex;

                                return (
                                    <div
                                        key={item.kode_ptn || item.nama}
                                        role="option"
                                        aria-selected={isSelected}
                                        onClick={() => handleSelect(item.nama)}
                                        onMouseEnter={() =>
                                            setHighlightedIndex(index)
                                        }
                                        className={cn(
                                            'group flex cursor-pointer items-start justify-between gap-3 rounded-xl p-2.5 text-left text-xs transition-colors',
                                            isSelected
                                                ? 'bg-blue-50/80 text-[#2563EB] dark:bg-blue-950/40 dark:text-blue-300'
                                                : isHighlighted
                                                  ? 'bg-slate-100 dark:bg-neutral-800'
                                                  : 'hover:bg-slate-50 dark:hover:bg-neutral-800/60',
                                        )}
                                    >
                                        <div className="min-w-0 flex-1 space-y-0.5">
                                            <div className="flex flex-wrap items-center gap-1.5">
                                                <span
                                                    className={cn(
                                                        'font-bold',
                                                        isSelected
                                                            ? 'text-[#2563EB] dark:text-blue-300'
                                                            : 'text-slate-900 dark:text-white',
                                                    )}
                                                >
                                                    {item.nama}
                                                </span>
                                                {item.is_ptnbh && (
                                                    <Badge
                                                        variant="outline"
                                                        className="border-emerald-200 bg-emerald-50 px-1.5 py-0 text-[10px] font-semibold text-emerald-700 dark:border-emerald-900/50 dark:bg-emerald-950/40 dark:text-emerald-300"
                                                    >
                                                        PTN-BH
                                                    </Badge>
                                                )}
                                                {item.is_vokasi && (
                                                    <Badge
                                                        variant="outline"
                                                        className="border-purple-200 bg-purple-50 px-1.5 py-0 text-[10px] font-semibold text-purple-700 dark:border-purple-900/50 dark:bg-purple-950/40 dark:text-purple-300"
                                                    >
                                                        Vokasi
                                                    </Badge>
                                                )}
                                                {item.is_ptkin && (
                                                    <Badge
                                                        variant="outline"
                                                        className="border-amber-200 bg-amber-50 px-1.5 py-0 text-[10px] font-semibold text-amber-700 dark:border-amber-900/50 dark:bg-amber-950/40 dark:text-amber-300"
                                                    >
                                                        PTKIN
                                                    </Badge>
                                                )}
                                            </div>

                                            {(item.nama_prov1 ||
                                                item.nama_kota) && (
                                                <div className="truncate text-[11px] text-slate-500 dark:text-slate-400">
                                                    {[
                                                        item.nama_kota,
                                                        item.nama_prov1,
                                                    ]
                                                        .filter(Boolean)
                                                        .join(' • ')}
                                                </div>
                                            )}
                                        </div>

                                        {isSelected && (
                                            <Check className="mt-0.5 size-4 shrink-0 text-[#2563EB] dark:text-blue-400" />
                                        )}
                                    </div>
                                );
                            })
                        )}
                    </div>
                </div>
            )}
        </div>
    );
}
