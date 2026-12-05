import { z } from 'zod';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { FieldGroup } from '@/components/ui/field';
import { submit, useAppForm } from '@/hooks/use-app-form';
import AppLayout from '@/layouts/AppLayout';
import type { Permission } from '@/types';

interface Props {
    permission?: Permission;
}

const permissionSchema = z.object({
    name: z
        .string()
        .trim()
        .regex(/^[a-z_]+\.[a-z_]+$/, 'Use the module.action format, for example campaign.create.'),
});

export default function Form({ permission }: Props) {
    const form = useAppForm({
        defaultValues: { name: permission?.name ?? '' },
        validators: { onSubmit: permissionSchema },
        onSubmit: ({ formApi }) =>
            permission
                ? submit(formApi, 'put', `/setting/permissions/${permission.id}`)
                : submit(formApi, 'post', '/setting/permissions'),
    });

    return (
        <Card className="max-w-2xl">
            <CardHeader>
                <CardTitle>{permission ? `Edit ${permission.name}` : 'New permission'}</CardTitle>
                <CardDescription>Roles can grant this permission once it exists.</CardDescription>
            </CardHeader>
            <CardContent>
                <form.AppForm>
                    <form.Form>
                        <FieldGroup>
                            <form.AppField name="name">
                                {(field) => <field.TextField label="Name" placeholder="campaign.create" />}
                            </form.AppField>
                            <div>
                                <form.SubmitButton>
                                    {permission ? 'Save permission' : 'Create permission'}
                                </form.SubmitButton>
                            </div>
                        </FieldGroup>
                    </form.Form>
                </form.AppForm>
            </CardContent>
        </Card>
    );
}

Form.layout = [
    AppLayout,
    { title: 'Permission', breadcrumbs: [{ title: 'Permissions', href: '/setting/permissions' }] },
];
