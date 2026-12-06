import { MonitorIcon, SmartphoneIcon } from 'lucide-react';
import { z } from 'zod';

import { confirmThen } from '@/components/resource-list';
import { SettingsNav } from '@/components/settings-nav';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { FieldGroup } from '@/components/ui/field';
import { submit, useAppForm } from '@/hooks/use-app-form';
import AppLayout from '@/layouts/AppLayout';

interface DeviceSession {
    ip_address: string | null;
    user_agent: string | null;
    last_activity: string;
    current: boolean;
}

interface Props {
    sessions: DeviceSession[];
    sessionsAvailable: boolean;
}

const passwordSchema = z.object({ password: z.string().min(1, 'Enter your password.') });

export default function Security({ sessions, sessionsAvailable }: Props) {
    return (
        <div className="flex max-w-2xl flex-col gap-6">
            <SettingsNav />
            <SessionsCard sessions={sessions} available={sessionsAvailable} />
            <DeleteAccountCard />
        </div>
    );
}

Security.layout = [AppLayout, { title: 'Security', breadcrumbs: [{ title: 'Settings' }] }];

function SessionsCard({ sessions, available }: { sessions: DeviceSession[]; available: boolean }) {
    const form = useAppForm({
        defaultValues: { password: '' },
        validators: { onSubmit: passwordSchema },
        onSubmit: ({ formApi }) =>
            submit(formApi, 'delete', '/settings/sessions', {
                preserveScroll: true,
                onSuccess: () => formApi.reset(),
            }),
    });

    return (
        <Card>
            <CardHeader>
                <CardTitle>Browser sessions</CardTitle>
                <CardDescription>
                    Where you're signed in. If you don't recognize a device, log out your other devices and change your
                    password.
                </CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-6">
                {available ? (
                    <ul className="flex flex-col gap-3">
                        {sessions.map((session, index) => (
                            <li key={index} className="flex items-center gap-3 text-sm">
                                {/Mobile|iPhone|Android/.test(session.user_agent ?? '') ? (
                                    <SmartphoneIcon className="size-5 text-muted-foreground" />
                                ) : (
                                    <MonitorIcon className="size-5 text-muted-foreground" />
                                )}
                                <div className="flex flex-col">
                                    <span className="font-medium">{describeDevice(session.user_agent)}</span>
                                    <span className="text-muted-foreground">
                                        {session.ip_address ?? 'Unknown address'} ·{' '}
                                        {session.current
                                            ? 'This device'
                                            : `Last active ${new Date(session.last_activity).toLocaleString()}`}
                                    </span>
                                </div>
                                {session.current && (
                                    <Badge variant="secondary" className="ml-auto">
                                        Current
                                    </Badge>
                                )}
                            </li>
                        ))}
                    </ul>
                ) : (
                    <p className="text-sm text-muted-foreground">
                        Listing sessions needs the database session driver (SESSION_DRIVER=database). Logging out your
                        other devices still works.
                    </p>
                )}
                <form.AppForm>
                    <form.Form>
                        <FieldGroup>
                            <form.AppField name="password">
                                {(field) => (
                                    <field.TextField
                                        label="Confirm with your password"
                                        type="password"
                                        autoComplete="current-password"
                                    />
                                )}
                            </form.AppField>
                            <div>
                                <form.SubmitButton>Log out other devices</form.SubmitButton>
                            </div>
                        </FieldGroup>
                    </form.Form>
                </form.AppForm>
            </CardContent>
        </Card>
    );
}

function DeleteAccountCard() {
    const form = useAppForm({
        defaultValues: { password: '' },
        validators: { onSubmit: passwordSchema },
        onSubmit: ({ formApi }) => submit(formApi, 'delete', '/settings/account'),
    });

    return (
        <Card className="border-destructive/40">
            <CardHeader>
                <CardTitle>Delete account</CardTitle>
                <CardDescription>
                    You'll be logged out everywhere and won't be able to sign in. An administrator can restore the
                    account later.
                </CardDescription>
            </CardHeader>
            <CardContent>
                <form.AppForm>
                    <form
                        noValidate
                        onSubmit={(event) => {
                            event.preventDefault();
                            confirmThen('Delete your account? You will be logged out everywhere.', () => {
                                void form.handleSubmit();
                            });
                        }}
                    >
                        <FieldGroup>
                            <form.AppField name="password">
                                {(field) => (
                                    <field.TextField
                                        label="Confirm with your password"
                                        type="password"
                                        autoComplete="current-password"
                                    />
                                )}
                            </form.AppField>
                            <div>
                                <Button type="submit" variant="destructive">
                                    Delete my account
                                </Button>
                            </div>
                        </FieldGroup>
                    </form>
                </form.AppForm>
            </CardContent>
        </Card>
    );
}

/** A rough "Browser on OS" for a user agent; good enough to recognize your own devices. */
function describeDevice(agent: string | null) {
    if (!agent) {
        return 'Unknown device';
    }

    const browser = [
        ['Edge', /Edg\//],
        ['Chrome', /Chrome\//],
        ['Firefox', /Firefox\//],
        ['Safari', /Safari\//],
    ].find(([, pattern]) => (pattern as RegExp).test(agent))?.[0];
    const os = [
        ['iOS', /iPhone|iPad/],
        ['Android', /Android/],
        ['Windows', /Windows/],
        ['macOS', /Mac OS X/],
        ['Linux', /Linux/],
    ].find(([, pattern]) => (pattern as RegExp).test(agent))?.[0];

    return `${browser ?? 'Browser'} on ${os ?? 'an unknown system'}`;
}
