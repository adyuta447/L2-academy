'use client';

import { useRouter } from 'next/navigation';
import { useCallback } from 'react';
import { toast } from 'sonner';
import { apiRequest } from '@/lib/api/request';
import type { ApiMethod, ApiResult } from '@/lib/api/request';

export interface VisitOptions {
    onSuccess?: (result: ApiResult) => void;
    onError?: (errors: Record<string, string>) => void;
    onFinish?: () => void;
    toastOnSuccess?: boolean;
}

export function useVisit() {
    const router = useRouter();

    return useCallback(
        async (method: ApiMethod, url: string, body?: unknown, options: VisitOptions = {}): Promise<ApiResult> => {
            try {
                const result = await apiRequest(method, url, body);

                if (result.ok) {
                    if (options.toastOnSuccess !== false && result.data.message) {
                        toast.success(result.data.message);
                    }
                    options.onSuccess?.(result);
                    if (result.data.redirect && url.startsWith('/api/auth/')) {
                        window.location.assign(result.data.redirect);
                    } else if (result.data.redirect) {
                        router.push(result.data.redirect);
                    } else {
                        router.refresh();
                    }
                } else if (result.status === 422) {
                    options.onError?.(result.errors);
                } else if (result.data.redirect) {
                    router.push(result.data.redirect);
                } else {
                    toast.error(result.data.message ?? 'Terjadi kesalahan. Silakan coba lagi.');
                }

                return result;
            } catch {
                toast.error('Server tidak dapat dihubungi. Silakan coba lagi.');

                return { ok: false, status: 0, data: {}, errors: {} };
            } finally {
                options.onFinish?.();
            }
        },
        [router],
    );
}
