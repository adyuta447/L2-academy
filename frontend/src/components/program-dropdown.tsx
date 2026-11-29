'use client';

import { usePathname } from 'next/navigation';
import { BookOpen, Brain, Check, ChevronDown } from 'lucide-react';
import { useEffect, useState } from 'react';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { useSidebar } from '@/components/ui/sidebar';
import { useIsMobile } from '@/hooks/use-mobile';
import { cn } from '@/lib/utils';

export type ProgramId = 'english' | 'logic';

interface ProgramItem {
    id: ProgramId;
    title: string;
    href: string;
    icon: typeof BookOpen;
    colorClass: string;
    activeSubtitle: string;
    inactiveSubtitle: string;
}

const programs: ProgramItem[] = [
    {
        id: 'english',
        title: 'English',
        href: '/english',
        icon: BookOpen,
        colorClass: 'bg-[#00c58e]',
        activeSubtitle: 'Aktif sekarang',
        inactiveSubtitle: 'Tersedia untuk dijelajahi',
    },
    {
        id: 'logic',
        title: 'Logic',
        href: '/logic',
        icon: Brain,
        colorClass: 'bg-indigo-600',
        activeSubtitle: 'Aktif sekarang',
        inactiveSubtitle: 'Tersedia untuk dijelajahi',
    },
];

export function ProgramDropdown() {
    const url = usePathname();
    const { state } = useSidebar();
    const isMobile = useIsMobile();
    const [open, setOpen] = useState(false);

    const [selectedId, setSelectedId] = useState<ProgramId>(() => {
        if (typeof window !== 'undefined') {
            const saved = localStorage.getItem('l2_active_program');
            if (saved === 'english' || saved === 'logic') {
                return saved;
            }
        }
        return 'english';
    });

    useEffect(() => {
        if (url.includes('/logic')) {
            setSelectedId('logic');
        } else if (url.includes('/english')) {
            setSelectedId('english');
        }
    }, [url]);

    const activeProgram =
        programs.find((p) => p.id === selectedId) || programs[0];

    const handleSelect = (id: ProgramId) => {
        setSelectedId(id);
        if (typeof window !== 'undefined') {
            localStorage.setItem('l2_active_program', id);
        }
        setOpen(false);
    };

    return (
        <DropdownMenu open={open} onOpenChange={setOpen}>
            <DropdownMenuTrigger asChild>
                <button
                    type="button"
                    className={cn(
                        'group flex w-full items-center justify-between gap-2.5 rounded-full border border-slate-200/90 bg-white px-3 py-2 text-left shadow-xs transition-all',
                        'hover:border-slate-300 hover:bg-slate-50/80 focus:outline-hidden',
                        'dark:border-neutral-800 dark:bg-neutral-900 dark:hover:border-neutral-700 dark:hover:bg-neutral-800/80',
                        'group-data-[collapsible=icon]:size-11! group-data-[collapsible=icon]:rounded-2xl group-data-[collapsible=icon]:p-0! group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:mx-auto',
                    )}
                    title={activeProgram.title}
                >
                    <div className="flex min-w-0 items-center gap-2.5 group-data-[collapsible=icon]:justify-center">
                        <div
                            className={cn(
                                'flex size-7 shrink-0 items-center justify-center rounded-xl text-white shadow-2xs transition-transform group-hover:scale-105',
                                activeProgram.colorClass,
                            )}
                        >
                            <activeProgram.icon className="size-4 text-white" color="white" />
                        </div>
                        <span className="truncate text-[13.5px] font-bold text-slate-800 group-data-[collapsible=icon]:hidden dark:text-white">
                            {activeProgram.title}
                        </span>
                    </div>
                    <ChevronDown
                        className={cn(
                            'size-4 shrink-0 text-slate-400 transition-transform duration-200 group-data-[collapsible=icon]:hidden',
                            open && 'rotate-180 text-slate-600 dark:text-slate-200',
                        )}
                    />
                </button>
            </DropdownMenuTrigger>

            <DropdownMenuContent
                align="start"
                side={isMobile ? 'bottom' : state === 'collapsed' ? 'right' : 'bottom'}
                sideOffset={8}
                className="w-72 rounded-3xl border border-slate-100 bg-white p-2.5 shadow-2xl dark:border-neutral-800 dark:bg-neutral-900"
            >
                <div className="px-3 pt-1.5 pb-2">
                    <span className="text-[11px] font-bold tracking-wider text-slate-400 uppercase dark:text-neutral-500">
                        PROGRAM
                    </span>
                </div>
                <div className="flex flex-col gap-1.5">
                    {programs.map((prog) => {
                        const isSelected = activeProgram.id === prog.id;

                        return (
                            <DropdownMenuItem
                                key={prog.id}
                                onClick={() => handleSelect(prog.id)}
                                className={cn(
                                    'flex cursor-pointer items-center gap-3.5 rounded-2xl p-2.5 transition-colors focus:bg-slate-100 dark:focus:bg-neutral-800',
                                    isSelected
                                        ? 'bg-slate-100/90 dark:bg-neutral-800'
                                        : 'hover:bg-slate-50 dark:hover:bg-neutral-800/50',
                                )}
                            >
                                <div
                                    className={cn(
                                        'flex size-10 shrink-0 items-center justify-center rounded-2xl text-white shadow-xs',
                                        prog.colorClass,
                                    )}
                                >
                                    <prog.icon className="size-5 text-white" color="white" />
                                </div>
                                <div className="flex min-w-0 flex-1 flex-col text-left">
                                    <span className="truncate text-sm font-bold text-slate-900 dark:text-white">
                                        {prog.title}
                                    </span>
                                    <span
                                        className={cn(
                                            'truncate text-xs font-medium mt-0.5',
                                            isSelected
                                                ? 'text-emerald-600 dark:text-emerald-400'
                                                : 'text-slate-400 dark:text-slate-500',
                                        )}
                                    >
                                        {isSelected
                                            ? prog.activeSubtitle
                                            : prog.inactiveSubtitle}
                                    </span>
                                </div>
                                {isSelected && (
                                    <Check className="ml-auto mr-1 size-5 shrink-0 stroke-[2.5] text-emerald-600 dark:text-emerald-400" />
                                )}
                            </DropdownMenuItem>
                        );
                    })}
                </div>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}

