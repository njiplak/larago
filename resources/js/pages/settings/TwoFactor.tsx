import { router } from '@inertiajs/react';
import { z } from 'zod';

import { SettingsNav } from '@/components/settings-nav';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { FieldGroup } from '@/components/ui/field';
import { submit, useAppForm } from '@/hooks/use-app-form';
import AppLayout from '@/layouts/AppLayout';

interface Props {
    enabled: boolean;
    pending: boolean;
    qrCode?: string;
    secretKey?: string;
    recoveryCodes?: string[];
}

const confirmationSchema = z.object({
    code: z
        .string()
        .trim()
        .regex(/^\d{6}$/, 'Enter the six-digit code from your app.'),
});

export default function TwoFactor({ enabled, pending, qrCode, secretKey, recoveryCodes }: Props) {
    return (
        <div className="flex max-w-2xl flex-col gap-6">
            <SettingsNav />
            <Card>
                <CardHeader>
                    <CardTitle className="flex items-center gap-2">
                        Two-factor authentication
                        <Badge variant={enabled ? 'default' : 'secondary'}>{enabled ? 'On' : 'Off'}</Badge>
                    </CardTitle>
                    <CardDescription>
                        After your password, you'll also enter a code from an authenticator app such as 1Password or
                        Google Authenticator.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    {enabled && (
                        <Button
                            variant="destructive"
                            onClick={() => router.delete('/settings/two-factor', { preserveScroll: true })}
                        >
                            Turn off
                        </Button>
                    )}
                    {!enabled && !pending && (
                        <Button onClick={() => router.post('/settings/two-factor', {}, { preserveScroll: true })}>
                            Turn on
                        </Button>
                    )}
                    {pending && qrCode && secretKey && <Setup qrCode={qrCode} secretKey={secretKey} />}
                </CardContent>
            </Card>

            {enabled && recoveryCodes && <RecoveryCodes codes={recoveryCodes} />}
        </div>
    );
}

TwoFactor.layout = [AppLayout, { title: 'Two-factor authentication', breadcrumbs: [{ title: 'Settings' }] }];

function Setup({ qrCode, secretKey }: { qrCode: string; secretKey: string }) {
    const form = useAppForm({
        defaultValues: { code: '' },
        validators: { onSubmit: confirmationSchema },
        onSubmit: ({ formApi }) =>
            submit(formApi, 'post', '/settings/two-factor/confirmation', { preserveScroll: true }),
    });

    return (
        <div className="flex flex-col gap-4">
            <p className="text-sm">Scan this code with your authenticator app, then enter the code it shows.</p>
            {/* The SVG is drawn on the server from the user's own secret, never from input... */}
            <div className="size-48 rounded-md border bg-white p-2" dangerouslySetInnerHTML={{ __html: qrCode }} />
            <p className="text-sm text-muted-foreground">
                Can't scan it? Enter this key instead: <code className="font-mono text-foreground">{secretKey}</code>
            </p>
            <form.AppForm>
                <form.Form>
                    <FieldGroup>
                        <form.AppField name="code">
                            {(field) => (
                                <field.TextField
                                    label="Code"
                                    inputMode="numeric"
                                    autoComplete="one-time-code"
                                    maxLength={6}
                                />
                            )}
                        </form.AppField>
                        <div>
                            <form.SubmitButton>Confirm and turn on</form.SubmitButton>
                        </div>
                    </FieldGroup>
                </form.Form>
            </form.AppForm>
        </div>
    );
}

function RecoveryCodes({ codes }: { codes: string[] }) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>Recovery codes</CardTitle>
                <CardDescription>
                    Each code signs you in once if you lose your device. Store them in a password manager.
                </CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
                <ul className="grid grid-cols-2 gap-1 rounded-md bg-muted p-4 font-mono text-sm">
                    {codes.map((code) => (
                        <li key={code}>{code}</li>
                    ))}
                </ul>
                <div>
                    <Button
                        variant="outline"
                        onClick={() => router.post('/settings/two-factor/recovery-codes', {}, { preserveScroll: true })}
                    >
                        Generate new codes
                    </Button>
                </div>
            </CardContent>
        </Card>
    );
}
