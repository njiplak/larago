import type { Method, VisitOptions } from '@inertiajs/core';
import { router } from '@inertiajs/react';
import { type AnyFormApi, createFormHook } from '@tanstack/react-form';

import { CheckboxField, Form, NumberField, SubmitButton, TextField } from '@/components/form-fields';
import { fieldContext, formContext } from '@/hooks/form-context';

export const { useAppForm } = createFormHook({
    fieldContext,
    formContext,
    fieldComponents: { TextField, NumberField, CheckboxField },
    formComponents: { Form, SubmitButton },
});

/**
 * Sends the form's values with an Inertia visit and resolves once the visit finishes,
 * so TanStack keeps `isSubmitting` true for the whole request. Server validation errors
 * land on the matching fields and clear as soon as the user edits that field.
 */
export function submit(
    form: AnyFormApi,
    method: Method,
    url: string,
    options: Omit<VisitOptions, 'method' | 'data'> = {},
) {
    return new Promise<void>((resolve) => {
        router.visit(url, {
            ...options,
            method,
            data: form.state.values,
            onError: (errors) => form.setErrorMap({ onSubmit: { fields: errors } }),
            onFinish: () => resolve(),
        });
    });
}
