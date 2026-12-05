'use client';

import { useRef, useState } from 'react';
import type { SyntheticEvent } from 'react';
import { api } from '@/lib/api/endpoints';
import { apiRequest } from '@/lib/api/request';

export function useMediaRecovery() {
    const recovering = useRef(false);
    const [failed, setFailed] = useState(false);

    const onError = async (event: SyntheticEvent<HTMLMediaElement>) => {
        const element = event.currentTarget;
        if (recovering.current) {
            setFailed(true);

            return;
        }
        recovering.current = true;
        const { currentTime, paused } = element;
        const session = await apiRequest('get', api.profile.show).catch(() => null);
        if (!session?.ok) {
            setFailed(true);

            return;
        }
        element.load();
        element.currentTime = currentTime;
        if (!paused) {
            void element.play().catch(() => undefined);
        }
    };

    const onPlaying = () => {
        recovering.current = false;
        setFailed(false);
    };

    return { failed, onError, onPlaying };
}
