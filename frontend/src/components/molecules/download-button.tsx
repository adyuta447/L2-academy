/** © 2026 adyuta447. All rights reserved. Part of the L2 landing design: see src/components/LICENSE. */
'use client';

import { useState } from 'react';
import { toast } from 'sonner';
import { PixelButton } from '@/components/atoms/pixel-button';
import { download } from '@/lib/api/download';

interface DownloadButtonProps {
    url: string;
    filename: string;
    children: string;
}

export function DownloadButton({ url, filename, children }: DownloadButtonProps) {
    const [busy, setBusy] = useState(false);

    const save = async () => {
        setBusy(true);
        const problem = await download(url, filename);
        setBusy(false);
        if (problem) {
            toast.error(problem);
        }
    };

    return (
        <PixelButton variant="ghost" size="sm" disabled={busy} onClick={() => void save()}>
            {busy ? 'Preparing' : children}
        </PixelButton>
    );
}
