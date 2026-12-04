import { Link } from '@inertiajs/react';
import { z } from 'zod';

import { FieldDescription, FieldGroup } from '@/components/ui/field';
import { submit, useAppForm } from '@/hooks/use-app-form';
import AuthLayout from '@/layouts/AuthLayout';

const schema = z.object({
    email: z.email('Enter a valid email address.'),
    password: z.string().min(1, 'Enter your password.'),
    remember: z.boolean(),
});

export default function Login() {
    const form = useAppForm({
        defaultValues: { email: '', password: '', remember: false },
        validators: { onSubmit: schema },
        onSubmit: ({ formApi }) => submit(formApi, 'post', '/login'),
    });

    return (
        <AuthLayout title="Log in to your account" description="Enter your email and password below to log in">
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
                        <form.AppField name="password">
                            {(field) => (
                                <field.TextField
                                    label="Password"
                                    type="password"
                                    autoComplete="current-password"
                                    corner={
                                        <Link
                                            href="/forgot-password"
                                            className="text-sm underline-offset-4 hover:underline"
                                        >
                                            Forgot password?
                                        </Link>
                                    }
                                />
                            )}
                        </form.AppField>
                        <form.AppField name="remember">
                            {(field) => <field.CheckboxField label="Remember me" />}
                        </form.AppField>
                        <form.SubmitButton>Log in</form.SubmitButton>
                        <FieldDescription className="text-center">
                            Don't have an account? <Link href="/register">Sign up</Link>
                        </FieldDescription>
                    </FieldGroup>
                </form.Form>
            </form.AppForm>
        </AuthLayout>
    );
}
