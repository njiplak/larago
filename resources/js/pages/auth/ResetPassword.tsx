import { z } from 'zod';

import { FieldGroup } from '@/components/ui/field';
import { submit, useAppForm } from '@/hooks/use-app-form';
import AuthLayout from '@/layouts/AuthLayout';

interface Props {
    token: string;
    email: string;
}

const schema = z
    .object({
        token: z.string(),
        email: z.email('Enter a valid email address.'),
        password: z.string().min(8, 'Use at least 8 characters.'),
        password_confirmation: z.string(),
    })
    .refine((values) => values.password === values.password_confirmation, {
        message: "Passwords don't match.",
        path: ['password_confirmation'],
    });

export default function ResetPassword({ token, email }: Props) {
    const form = useAppForm({
        defaultValues: { token, email, password: '', password_confirmation: '' },
        validators: { onSubmit: schema },
        onSubmit: ({ formApi }) => submit(formApi, 'post', '/reset-password'),
    });

    return (
        <AuthLayout title="Reset password" description="Please enter your new password below">
            <form.AppForm>
                <form.Form>
                    <FieldGroup>
                        <form.AppField name="email">
                            {(field) => (
                                <field.TextField label="Email address" type="email" autoComplete="username" readOnly />
                            )}
                        </form.AppField>
                        <form.AppField name="password">
                            {(field) => (
                                <field.TextField
                                    label="Password"
                                    type="password"
                                    autoComplete="new-password"
                                    autoFocus
                                />
                            )}
                        </form.AppField>
                        <form.AppField name="password_confirmation">
                            {(field) => (
                                <field.TextField label="Confirm password" type="password" autoComplete="new-password" />
                            )}
                        </form.AppField>
                        <form.SubmitButton>Reset password</form.SubmitButton>
                    </FieldGroup>
                </form.Form>
            </form.AppForm>
        </AuthLayout>
    );
}
