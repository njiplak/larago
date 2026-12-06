import { router, usePage } from '@inertiajs/react';
import { CopyIcon } from 'lucide-react';
import { z } from 'zod';

import { confirmThen } from '@/components/resource-list';
import { SettingsNav } from '@/components/settings-nav';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import { Field, FieldGroup, FieldLabel, FieldLegend, FieldSet } from '@/components/ui/field';
import { submit, useAppForm } from '@/hooks/use-app-form';
import AppLayout from '@/layouts/AppLayout';
import type { ApiToken } from '@/types';

interface Props {
    tokens: ApiToken[];
}

const tokenSchema = z.object({
    name: z.string().trim().min(1, 'Name the token, such as "CI deploys".').max(255),
    abilities: z.array(z.string()),
});

export default function ApiTokens({ tokens }: Props) {
    const { flash } = usePage();

    return (
        <div className="flex max-w-2xl flex-col gap-6">
            <SettingsNav />
            {flash.token && <NewTokenCard token={flash.token} />}
            <CreateTokenCard />
            <TokensCard tokens={tokens} />
        </div>
    );
}

ApiTokens.layout = [AppLayout, { title: 'API tokens', breadcrumbs: [{ title: 'Settings' }] }];

function NewTokenCard({ token }: { token: string }) {
    return (
        <Card className="border-primary/40">
            <CardHeader>
                <CardTitle>Copy your new token</CardTitle>
                <CardDescription>
                    It won't be shown again. Send it as <code>Authorization: Bearer &lt;token&gt;</code> to the API
                    under <code>/api</code>.
                </CardDescription>
            </CardHeader>
            <CardContent className="flex-row items-center gap-2">
                <code className="flex-1 truncate rounded-md bg-muted px-3 py-2 font-mono text-sm">{token}</code>
                <Button
                    variant="outline"
                    size="sm"
                    onClick={() => void navigator.clipboard.writeText(token)}
                    aria-label="Copy token"
                >
                    <CopyIcon />
                    Copy
                </Button>
            </CardContent>
        </Card>
    );
}

function CreateTokenCard() {
    const { permissions } = usePage().props.auth;
    const modules = groupByModule(permissions);
    const form = useAppForm({
        defaultValues: { name: '', abilities: [] as string[] },
        validators: { onSubmit: tokenSchema },
        onSubmit: ({ formApi }) =>
            submit(formApi, 'post', '/settings/api-tokens', {
                preserveScroll: true,
                onSuccess: () => formApi.reset(),
            }),
    });

    return (
        <Card>
            <CardHeader>
                <CardTitle>Create a token</CardTitle>
                <CardDescription>
                    A token acts as you, limited to the permissions you tick. It loses any permission you lose later.
                </CardDescription>
            </CardHeader>
            <CardContent>
                <form.AppForm>
                    <form.Form>
                        <FieldGroup>
                            <form.AppField name="name">
                                {(field) => <field.TextField label="Name" autoComplete="off" />}
                            </form.AppField>
                            {modules.length > 0 && (
                                <form.AppField name="abilities">
                                    {(field) => (
                                        <FieldSet>
                                            <FieldLegend variant="label">Permissions</FieldLegend>
                                            <div className="grid gap-3 sm:grid-cols-2">
                                                {modules.map(([module, names]) => (
                                                    <div key={module} className="flex flex-col gap-2">
                                                        <span className="text-sm font-medium capitalize">{module}</span>
                                                        {names.map((name) => (
                                                            <Field key={name} orientation="horizontal">
                                                                <Checkbox
                                                                    id={`ability-${name}`}
                                                                    checked={field.state.value.includes(name)}
                                                                    onCheckedChange={(checked) =>
                                                                        field.handleChange(
                                                                            checked
                                                                                ? [...field.state.value, name]
                                                                                : field.state.value.filter(
                                                                                      (held) => held !== name,
                                                                                  ),
                                                                        )
                                                                    }
                                                                />
                                                                <FieldLabel
                                                                    htmlFor={`ability-${name}`}
                                                                    className="font-normal"
                                                                >
                                                                    {name.split('.')[1]}
                                                                </FieldLabel>
                                                            </Field>
                                                        ))}
                                                    </div>
                                                ))}
                                            </div>
                                        </FieldSet>
                                    )}
                                </form.AppField>
                            )}
                            <div>
                                <form.SubmitButton>Create token</form.SubmitButton>
                            </div>
                        </FieldGroup>
                    </form.Form>
                </form.AppForm>
            </CardContent>
        </Card>
    );
}

function TokensCard({ tokens }: { tokens: ApiToken[] }) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>Your tokens</CardTitle>
                <CardDescription>Revoke a token you no longer use, or one that may have leaked.</CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col divide-y">
                {tokens.length === 0 && <p className="text-sm text-muted-foreground">You have no tokens yet.</p>}
                {tokens.map((token) => (
                    <div key={token.id} className="flex items-center gap-3 py-3 text-sm">
                        <div className="flex min-w-0 flex-col gap-1">
                            <span className="font-medium">{token.name}</span>
                            <span className="text-muted-foreground">
                                {token.last_used_at
                                    ? `Last used ${new Date(token.last_used_at).toLocaleString()}`
                                    : 'Never used'}
                            </span>
                            <div className="flex flex-wrap gap-1">
                                {token.abilities.length === 0 && <Badge variant="outline">No permissions</Badge>}
                                {token.abilities.map((ability) => (
                                    <Badge key={ability} variant="secondary">
                                        {ability}
                                    </Badge>
                                ))}
                            </div>
                        </div>
                        <Button
                            variant="ghost"
                            size="sm"
                            className="ml-auto"
                            onClick={() =>
                                confirmThen(`Revoke ${token.name}? Clients using it stop working at once.`, () =>
                                    router.delete(`/settings/api-tokens/${token.id}`, { preserveScroll: true }),
                                )
                            }
                        >
                            Revoke
                        </Button>
                    </div>
                ))}
            </CardContent>
        </Card>
    );
}

function groupByModule(permissions: string[]) {
    const modules = new Map<string, string[]>();
    for (const name of permissions) {
        const module = name.split('.')[0];
        modules.set(module, [...(modules.get(module) ?? []), name]);
    }

    return [...modules.entries()];
}
