import { usePage } from '@inertiajs/react';
import { z } from 'zod';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { FieldGroup } from '@/components/ui/field';
import { submit, useAppForm } from '@/hooks/use-app-form';
import AppLayout from '@/layouts/AppLayout';

const profileSchema = z.object({
    name: z.string().trim().min(1, 'Enter your name.').max(255),
    email: z.email('Enter a valid email address.').max(255),
});

const passwordSchema = z
    .object({
        current_password: z.string().min(1, 'Enter your current password.'),
        password: z.string().min(8, 'Use at least 8 characters.'),
        password_confirmation: z.string(),
    })
    .refine((values) => values.password === values.password_confirmation, {
        message: "Passwords don't match.",
        path: ['password_confirmation'],
    });

export default function Profile() {
    return (
        <div className="flex max-w-2xl flex-col gap-6">
            <ProfileForm />
            <PasswordForm />
        </div>
    );
}

Profile.layout = [
    AppLayout,
    {
        breadcrumbs: [
            { title: 'Settings', href: '/settings/profile' },
            { title: 'Profile', href: '/settings/profile' },
        ],
    },
];

function ProfileForm() {
    const { user } = usePage().props.auth;

    const form = useAppForm({
        defaultValues: { name: user?.name ?? '', email: user?.email ?? '' },
        validators: { onSubmit: profileSchema },
        onSubmit: ({ formApi }) => submit(formApi, 'patch', '/settings/profile', { preserveScroll: true }),
    });

    return (
        <Card>
            <CardHeader>
                <CardTitle>Profile information</CardTitle>
                <CardDescription>Update your name and email address.</CardDescription>
            </CardHeader>
            <CardContent>
                <form.AppForm>
                    <form.Form>
                        <FieldGroup>
                            <form.AppField name="name">
                                {(field) => <field.TextField label="Name" autoComplete="name" />}
                            </form.AppField>
                            <form.AppField name="email">
                                {(field) => <field.TextField label="Email address" type="email" autoComplete="email" />}
                            </form.AppField>
                            <div>
                                <form.SubmitButton>Save</form.SubmitButton>
                            </div>
                        </FieldGroup>
                    </form.Form>
                </form.AppForm>
            </CardContent>
        </Card>
    );
}

function PasswordForm() {
    const form = useAppForm({
        defaultValues: { current_password: '', password: '', password_confirmation: '' },
        validators: { onSubmit: passwordSchema },
        onSubmit: ({ formApi }) =>
            submit(formApi, 'put', '/settings/password', {
                preserveScroll: true,
                onSuccess: () => formApi.reset(),
            }),
    });

    return (
        <Card>
            <CardHeader>
                <CardTitle>Update password</CardTitle>
                <CardDescription>Use a long, random password to keep your account secure.</CardDescription>
            </CardHeader>
            <CardContent>
                <form.AppForm>
                    <form.Form>
                        <FieldGroup>
                            <form.AppField name="current_password">
                                {(field) => (
                                    <field.TextField
                                        label="Current password"
                                        type="password"
                                        autoComplete="current-password"
                                    />
                                )}
                            </form.AppField>
                            <form.AppField name="password">
                                {(field) => (
                                    <field.TextField label="New password" type="password" autoComplete="new-password" />
                                )}
                            </form.AppField>
                            <form.AppField name="password_confirmation">
                                {(field) => (
                                    <field.TextField
                                        label="Confirm password"
                                        type="password"
                                        autoComplete="new-password"
                                    />
                                )}
                            </form.AppField>
                            <div>
                                <form.SubmitButton>Save password</form.SubmitButton>
                            </div>
                        </FieldGroup>
                    </form.Form>
                </form.AppForm>
            </CardContent>
        </Card>
    );
}
