import { z } from 'zod';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import { Field, FieldGroup, FieldLabel, FieldLegend, FieldSet } from '@/components/ui/field';
import { submit, useAppForm } from '@/hooks/use-app-form';
import AppLayout from '@/layouts/AppLayout';
import type { PermissionGroup, Role } from '@/types';

interface Props {
    role?: Role;
    permissions: PermissionGroup[];
}

const roleSchema = z.object({
    name: z.string().trim().min(1, 'Enter a name for the role.').max(255),
    permissions: z.array(z.number()),
});

export default function Form({ role, permissions }: Props) {
    const form = useAppForm({
        defaultValues: {
            name: role?.name ?? '',
            permissions: role?.permissions?.map((permission) => permission.id) ?? [],
        },
        validators: { onSubmit: roleSchema },
        onSubmit: ({ formApi }) =>
            role ? submit(formApi, 'put', `/setting/roles/${role.id}`) : submit(formApi, 'post', '/setting/roles'),
    });

    return (
        <Card className="max-w-2xl">
            <CardHeader>
                <CardTitle>{role ? `Edit ${role.name}` : 'New role'}</CardTitle>
                <CardDescription>Choose what users holding this role may do.</CardDescription>
            </CardHeader>
            <CardContent>
                <form.AppForm>
                    <form.Form>
                        <FieldGroup>
                            <form.AppField name="name">{(field) => <field.TextField label="Name" />}</form.AppField>

                            <form.Field name="permissions">
                                {(field) =>
                                    permissions.map((group) => (
                                        <FieldSet key={group.module}>
                                            <FieldLegend variant="label" className="capitalize">
                                                {group.module}
                                            </FieldLegend>
                                            <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                                                {group.permissions.map((permission) => (
                                                    <Field key={permission.id} orientation="horizontal">
                                                        <Checkbox
                                                            id={`permission-${permission.id}`}
                                                            checked={field.state.value.includes(permission.id)}
                                                            onCheckedChange={(checked) =>
                                                                field.handleChange(
                                                                    checked
                                                                        ? [...field.state.value, permission.id]
                                                                        : field.state.value.filter(
                                                                              (id) => id !== permission.id,
                                                                          ),
                                                                )
                                                            }
                                                        />
                                                        <FieldLabel
                                                            htmlFor={`permission-${permission.id}`}
                                                            className="font-normal"
                                                        >
                                                            {permission.name.split('.')[1] ?? permission.name}
                                                        </FieldLabel>
                                                    </Field>
                                                ))}
                                            </div>
                                        </FieldSet>
                                    ))
                                }
                            </form.Field>

                            <div>
                                <form.SubmitButton>{role ? 'Save role' : 'Create role'}</form.SubmitButton>
                            </div>
                        </FieldGroup>
                    </form.Form>
                </form.AppForm>
            </CardContent>
        </Card>
    );
}

Form.layout = [AppLayout, { title: 'Role', breadcrumbs: [{ title: 'Roles', href: '/setting/roles' }] }];
