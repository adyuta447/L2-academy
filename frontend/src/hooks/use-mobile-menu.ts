'use client';

/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
import { useEffect, useRef, useState } from 'react';
import { scrollControl } from '@/lib/landing/scroll-control';

export function useMobileMenu() {
    const [open, setOpen] = useState(false);
    const buttonRef = useRef<HTMLButtonElement>(null);
    const menuRef = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (!open) {
            return;
        }

        scrollControl.stop();
        menuRef.current?.querySelector<HTMLElement>('a')?.focus();

        const onKey = (event: KeyboardEvent) => {
            if (event.key === 'Escape') {
                setOpen(false);
                buttonRef.current?.focus();
            }

            if (event.key === 'Tab' && menuRef.current) {
                const items = [buttonRef.current, ...menuRef.current.querySelectorAll<HTMLElement>('a')].filter(Boolean) as HTMLElement[];
                const first = items[0];
                const last = items[items.length - 1];

                if (event.shiftKey && document.activeElement === first) {
                    event.preventDefault();
                    last.focus();
                } else if (!event.shiftKey && document.activeElement === last) {
                    event.preventDefault();
                    first.focus();
                }
            }
        };

        document.addEventListener('keydown', onKey);

        return () => {
            document.removeEventListener('keydown', onKey);
            scrollControl.start();
        };
    }, [open]);

    return {
        open,
        buttonRef,
        menuRef,
        toggle: () => setOpen((value) => !value),
        close: () => setOpen(false),
    };
}
