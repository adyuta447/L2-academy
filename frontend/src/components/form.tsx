'use client';

import { useRef, useState } from 'react';
import type { FormEvent, ReactNode } from 'react';
import type { ApiMethod } from '@/lib/api/request';
import { useVisit } from '@/hooks/use-visit';

interface FormRenderState {
    processing: boolean;
    errors: Record<string, string>;
    recentlySuccessful: boolean;
    resetAndClearErrors: () => void;
}

interface FormProps {
    action: string;
    method?: ApiMethod;
    className?: string;
    transform?: (data: Record<string, unknown>) => Record<string, unknown>;
    resetOnSuccess?: boolean | string[];
    resetOnError?: string[];
    disableWhileProcessing?: boolean;
    onSuccess?: () => void;
    onError?: (errors: Record<string, string>) => void;
    children: (state: FormRenderState) => ReactNode;
}

export function Form({
    action,
    method = 'post',
    className,
    transform,
    resetOnSuccess,
    resetOnError,
    disableWhileProcessing,
    onSuccess,
    onError,
    children,
}: FormProps) {
    const formRef = useRef<HTMLFormElement>(null);
    const [processing, setProcessing] = useState(false);
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [recentlySuccessful, setRecentlySuccessful] = useState(false);
    const visit = useVisit();

    const clearFields = (fields: boolean | string[] | undefined) => {
        const form = formRef.current;
        if (!form || !fields) {
            return;
        }
        if (fields === true) {
            form.reset();
            return;
        }
        for (const name of fields) {
            const field = form.elements.namedItem(name);
            if (field instanceof HTMLInputElement || field instanceof HTMLTextAreaElement) {
                field.value = '';
            }
        }
    };

    const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        setProcessing(true);
        setErrors({});

        const values = collect(event.currentTarget);

        await visit(method, action, transform ? transform(values) : values, {
            onSuccess: () => {
                clearFields(resetOnSuccess);
                setRecentlySuccessful(true);
                setTimeout(() => setRecentlySuccessful(false), 2000);
                onSuccess?.();
            },
            onError: (fieldErrors) => {
                setErrors(fieldErrors);
                clearFields(resetOnError);
                onError?.(fieldErrors);
            },
            onFinish: () => setProcessing(false),
        });
    };

    return (
        <form ref={formRef} onSubmit={handleSubmit} className={className} noValidate={false}>
            <fieldset disabled={disableWhileProcessing && processing} className="contents">
                {children({
                    processing,
                    errors,
                    recentlySuccessful,
                    resetAndClearErrors: () => {
                        formRef.current?.reset();
                        setErrors({});
                    },
                })}
            </fieldset>
        </form>
    );
}

export function collect(form: HTMLFormElement): Record<string, unknown> {
    const values: Record<string, unknown> = {};
    for (const [key, raw] of new FormData(form).entries()) {
        const value = raw === 'on' && form.querySelector(`input[type=checkbox][name="${CSS.escape(key)}"]`) ? true : raw;
        if (key in values) {
            const existing = values[key];
            values[key] = Array.isArray(existing) ? [...existing, value] : [existing, value];
        } else {
            values[key] = value;
        }
    }

    return values;
}
