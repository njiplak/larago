import { Link, usePage } from '@inertiajs/react';
import { z } from 'zod';

import { SocialButtons } from '@/components/social-buttons';
import { FieldDescription, FieldGroup } from '@/components/ui/field';
import { submit, useAppForm } from '@/hooks/use-app-form';
import AuthLayout from '@/layouts/AuthLayout';

const schema = z
    .object({
        name: z.string().trim().min(1, 'Enter your name.').max(255),
        email: z.email('Enter a valid email address.').max(255),
        password: z.string().min(8, 'Use at least 8 characters.'),
        password_confirmation: z.string(),
    })
    .refine((values) => values.password === values.password_confirmation, {
        message: "Passwords don't match.",
        path: ['password_confirmation'],
    });

interface Props {
    /** The address an invitation link was signed for, while sign-up is invite-only. */
    invitedEmail: string;
}

export default function Register({ invitedEmail }: Props) {
    // An invitation's signature covers the whole URL, so the form posts back to it, query string included...
    const { url } = usePage();
    const form = useAppForm({
        defaultValues: { name: '', email: invitedEmail, password: '', password_confirmation: '' },
        validators: { onSubmit: schema },
        onSubmit: ({ formApi }) => submit(formApi, 'post', invitedEmail ? url : '/register'),
    });

    return (
        <AuthLayout title="Create an account" description="Enter your details below to create your account">
            <form.AppForm>
                <form.Form>
                    <FieldGroup>
                        {invitedEmail === '' && <SocialButtons />}
                        <form.AppField name="name">
                            {(field) => <field.TextField label="Name" autoComplete="name" autoFocus />}
                        </form.AppField>
                        <form.AppField name="email">
                            {(field) => (
                                <field.TextField
                                    label="Email address"
                                    type="email"
                                    autoComplete="email"
                                    placeholder="email@example.com"
                                    readOnly={invitedEmail !== ''}
                                />
                            )}
                        </form.AppField>
                        <form.AppField name="password">
                            {(field) => (
                                <field.TextField label="Password" type="password" autoComplete="new-password" />
                            )}
                        </form.AppField>
                        <form.AppField name="password_confirmation">
                            {(field) => (
                                <field.TextField label="Confirm password" type="password" autoComplete="new-password" />
                            )}
                        </form.AppField>
                        <form.SubmitButton>Create account</form.SubmitButton>
                        <FieldDescription className="text-center">
                            Already have an account? <Link href="/login">Log in</Link>
                        </FieldDescription>
                    </FieldGroup>
                </form.Form>
            </form.AppForm>
        </AuthLayout>
    );
}
