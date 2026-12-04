import { Link } from '@inertiajs/react';
import { z } from 'zod';

import { FieldDescription, FieldGroup } from '@/components/ui/field';
import { submit, useAppForm } from '@/hooks/use-app-form';
import AuthLayout from '@/layouts/AuthLayout';

const schema = z.object({
    email: z.email('Enter a valid email address.'),
});

export default function ForgotPassword() {
    const form = useAppForm({
        defaultValues: { email: '' },
        validators: { onSubmit: schema },
        onSubmit: ({ formApi }) => submit(formApi, 'post', '/forgot-password'),
    });

    return (
        <AuthLayout title="Forgot password" description="Enter your email to receive a password reset link">
            <form.AppForm>
                <form.Form>
                    <FieldGroup>
                        <form.AppField name="email">
                            {(field) => (
                                <field.TextField
                                    label="Email address"
                                    type="email"
                                    autoComplete="email"
                                    placeholder="email@example.com"
                                    autoFocus
                                />
                            )}
                        </form.AppField>
                        <form.SubmitButton>Email password reset link</form.SubmitButton>
                        <FieldDescription className="text-center">
                            Or, return to <Link href="/login">log in</Link>
                        </FieldDescription>
                    </FieldGroup>
                </form.Form>
            </form.AppForm>
        </AuthLayout>
    );
}
