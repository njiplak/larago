import { z } from 'zod';

import { ChoiceSelect } from '@/components/resource-list';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { submit, useAppForm } from '@/hooks/use-app-form';
import AppLayout from '@/layouts/AppLayout';
import type { Role, User } from '@/types';

interface Props {
    user?: User;
    roles: Role[];
}

export default function Form({ user, roles }: Props) {
    const userSchema = z.object({
        name: z.string().trim().min(1, 'Enter a name.').max(255),
        email: z.email('Enter a valid email address.').max(255),
        password: user ? z.string() : z.string().min(8, 'Use at least 8 characters.'),
        role: z.number().nullable(),
    });

    const form = useAppForm({
        defaultValues: {
            name: user?.name ?? '',
            email: user?.email ?? '',
            password: '',
            role: user?.roles?.[0]?.id ?? (null as number | null),
        },
        validators: { onSubmit: userSchema },
        onSubmit: ({ formApi }) =>
            user ? submit(formApi, 'put', `/setting/users/${user.id}`) : submit(formApi, 'post', '/setting/users'),
    });

    const roleChoices = [
        { value: '', label: 'No role' },
        ...roles.map((role) => ({ value: String(role.id), label: role.name })),
    ];

    return (
        <Card className="max-w-2xl">
            <CardHeader>
                <CardTitle>{user ? `Edit ${user.name}` : 'New user'}</CardTitle>
                <CardDescription>
                    {user ? 'Leave the password blank to keep the current one.' : 'The user signs in with this email.'}
                </CardDescription>
            </CardHeader>
            <CardContent>
                <form.AppForm>
                    <form.Form>
                        <FieldGroup>
                            <form.AppField name="name">{(field) => <field.TextField label="Name" />}</form.AppField>
                            <form.AppField name="email">
                                {(field) => <field.TextField label="Email address" type="email" autoComplete="off" />}
                            </form.AppField>
                            <form.AppField name="password">
                                {(field) => (
                                    <field.TextField label="Password" type="password" autoComplete="new-password" />
                                )}
                            </form.AppField>
                            <form.Field name="role">
                                {(field) => (
                                    <Field>
                                        <FieldLabel>Role</FieldLabel>
                                        <ChoiceSelect
                                            label="Role"
                                            value={field.state.value === null ? '' : String(field.state.value)}
                                            choices={roleChoices}
                                            onChange={(value) =>
                                                field.handleChange(value === '' ? null : Number(value))
                                            }
                                        />
                                        {!field.state.meta.isValid && (
                                            <FieldError
                                                errors={field.state.meta.errors.map((error) => ({
                                                    message: typeof error === 'string' ? error : error?.message,
                                                }))}
                                            />
                                        )}
                                    </Field>
                                )}
                            </form.Field>
                            <div>
                                <form.SubmitButton>{user ? 'Save user' : 'Create user'}</form.SubmitButton>
                            </div>
                        </FieldGroup>
                    </form.Form>
                </form.AppForm>
            </CardContent>
        </Card>
    );
}

Form.layout = [AppLayout, { title: 'User', breadcrumbs: [{ title: 'Users', href: '/setting/users' }] }];
