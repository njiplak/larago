import { Link, router, usePage } from '@inertiajs/react';
import { useRef } from 'react';
import { z } from 'zod';

import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { FieldError, FieldGroup } from '@/components/ui/field';
import { SettingsNav } from '@/components/settings-nav';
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
            <SettingsNav />
            <AvatarForm />
            <ProfileForm />
            <PasswordForm />
            <TwoFactorLink />
        </div>
    );
}

Profile.layout = [AppLayout, { title: 'Profile', breadcrumbs: [{ title: 'Settings' }] }];

function AvatarForm() {
    const { auth, errors } = usePage().props;
    const input = useRef<HTMLInputElement>(null);

    const upload = (file: File) =>
        router.post('/settings/avatar', { avatar: file }, { forceFormData: true, preserveScroll: true });

    return (
        <Card>
            <CardHeader>
                <CardTitle>Avatar</CardTitle>
                <CardDescription>A JPEG, PNG, or WebP image up to 2 MB.</CardDescription>
            </CardHeader>
            <CardContent className="flex items-center gap-4">
                <Avatar className="size-16">
                    {auth.avatar && <AvatarImage src={auth.avatar} alt={auth.user?.name} />}
                    <AvatarFallback>{auth.user?.name.charAt(0).toUpperCase()}</AvatarFallback>
                </Avatar>
                <div className="flex flex-col gap-2">
                    <div className="flex gap-2">
                        <input
                            ref={input}
                            type="file"
                            accept="image/jpeg,image/png,image/webp"
                            className="hidden"
                            onChange={(event) => {
                                const file = event.target.files?.[0];
                                if (file) {
                                    upload(file);
                                }
                                event.target.value = '';
                            }}
                        />
                        <Button size="sm" variant="outline" onClick={() => input.current?.click()}>
                            Upload new
                        </Button>
                        {auth.avatar && (
                            <Button
                                size="sm"
                                variant="ghost"
                                onClick={() => router.delete('/settings/avatar', { preserveScroll: true })}
                            >
                                Remove
                            </Button>
                        )}
                    </div>
                    {errors.avatar && <FieldError errors={[{ message: errors.avatar }]} />}
                </div>
            </CardContent>
        </Card>
    );
}

function TwoFactorLink() {
    const { auth, features } = usePage().props;

    if (!features.twoFactor) {
        return null;
    }

    return (
        <Card>
            <CardHeader>
                <CardTitle>Two-factor authentication</CardTitle>
                <CardDescription>
                    {auth.user?.two_factor_confirmed_at
                        ? 'On. Your account also asks for a code from your authenticator app.'
                        : 'Off. Add a code from an authenticator app to your sign-in.'}
                </CardDescription>
            </CardHeader>
            <CardContent>
                <Link href="/settings/two-factor" className={buttonVariants({ variant: 'outline', size: 'sm' })}>
                    Manage
                </Link>
            </CardContent>
        </Card>
    );
}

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
