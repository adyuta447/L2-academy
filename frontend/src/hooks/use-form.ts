'use client';

import { useCallback, useRef, useState } from 'react';
import type { ApiMethod } from '@/lib/api/request';
import { useVisit } from '@/hooks/use-visit';
import type { VisitOptions } from '@/hooks/use-visit';

export interface FormSubmitOptions extends VisitOptions {
    forceFormData?: boolean;
}

type SetData<T> = {
    <K extends keyof T>(key: K, value: T[K]): void;
    (values: T | ((previous: T) => T)): void;
};

export function useForm<T extends Record<string, unknown>>(initial: T) {
    const defaults = useRef(initial);
    const [data, setDataState] = useState<T>(initial);
    const [errors, setErrors] = useState<Partial<Record<keyof T | string, string>>>({});
    const [processing, setProcessing] = useState(false);
    const [recentlySuccessful, setRecentlySuccessful] = useState(false);
    const visit = useVisit();

    const setData = useCallback(((keyOrValues: keyof T | T | ((previous: T) => T), value?: unknown) => {
        if (typeof keyOrValues === 'function') {
            setDataState(keyOrValues as (previous: T) => T);
        } else if (typeof keyOrValues === 'object') {
            setDataState(keyOrValues as T);
        } else {
            setDataState((previous) => ({ ...previous, [keyOrValues]: value }));
        }
    }) as SetData<T>, []);

    const reset = useCallback((...fields: (keyof T)[]) => {
        setDataState((previous) => {
            if (fields.length === 0) {
                return defaults.current;
            }
            const next = { ...previous };
            for (const field of fields) {
                next[field] = defaults.current[field];
            }

            return next;
        });
    }, []);

    const submit = useCallback(
        async (method: ApiMethod, url: string, options: FormSubmitOptions = {}) => {
            setProcessing(true);
            setErrors({});

            const body = options.forceFormData ? toFormData(data) : data;

            return visit(method, url, body, {
                ...options,
                onSuccess: (result) => {
                    setRecentlySuccessful(true);
                    setTimeout(() => setRecentlySuccessful(false), 2000);
                    options.onSuccess?.(result);
                },
                onError: (fieldErrors) => {
                    setErrors(fieldErrors as Partial<Record<keyof T | string, string>>);
                    options.onError?.(fieldErrors);
                },
                onFinish: () => {
                    setProcessing(false);
                    options.onFinish?.();
                },
            });
        },
        [data, visit],
    );

    return {
        data,
        setData,
        errors,
        processing,
        recentlySuccessful,
        reset,
        clearErrors: () => setErrors({}),
        setError: (field: keyof T | string, message: string) => setErrors((previous) => ({ ...previous, [field]: message })),
        post: (url: string, options?: FormSubmitOptions) => submit('post', url, options),
        put: (url: string, options?: FormSubmitOptions) => submit('put', url, options),
        patch: (url: string, options?: FormSubmitOptions) => submit('patch', url, options),
        delete: (url: string, options?: FormSubmitOptions) => submit('delete', url, options),
    };
}

function toFormData(values: Record<string, unknown>): FormData {
    const formData = new FormData();
    for (const [key, value] of Object.entries(values)) {
        if (value instanceof Blob) {
            formData.append(key, value);
        } else if (typeof value === 'boolean') {
            formData.append(key, value ? '1' : '0');
        } else if (value !== null && value !== undefined) {
            formData.append(key, String(value));
        } else {
            formData.append(key, '');
        }
    }

    return formData;
}
