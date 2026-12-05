import { z } from 'zod';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { FieldGroup } from '@/components/ui/field';
import { submit, useAppForm } from '@/hooks/use-app-form';
import AppLayout from '@/layouts/AppLayout';
import type { Setting } from '@/types';

interface Props {
    setting?: Setting;
}

const settingSchema = z.object({
    key: z.string().trim().min(1, 'Enter a key.').max(255),
    value: z.string(),
});

export default function Form({ setting }: Props) {
    const form = useAppForm({
        defaultValues: { key: setting?.key ?? '', value: setting?.value ?? '' },
        validators: { onSubmit: settingSchema },
        onSubmit: ({ formApi }) =>
            setting
                ? submit(formApi, 'put', `/setting/settings/${setting.id}`)
                : submit(formApi, 'post', '/setting/settings'),
    });

    return (
        <Card className="max-w-2xl">
            <CardHeader>
                <CardTitle>{setting ? `Edit ${setting.key}` : 'New setting'}</CardTitle>
                <CardDescription>
                    The application reads the value by its key. An empty value counts as unset.
                </CardDescription>
            </CardHeader>
            <CardContent>
                <form.AppForm>
                    <form.Form>
                        <FieldGroup>
                            <form.AppField name="key">
                                {(field) => <field.TextField label="Key" placeholder="app_name" autoComplete="off" />}
                            </form.AppField>
                            <form.AppField name="value">
                                {(field) => <field.TextField label="Value" autoComplete="off" />}
                            </form.AppField>
                            <div>
                                <form.SubmitButton>{setting ? 'Save setting' : 'Create setting'}</form.SubmitButton>
                            </div>
                        </FieldGroup>
                    </form.Form>
                </form.AppForm>
            </CardContent>
        </Card>
    );
}

Form.layout = [AppLayout, { title: 'Setting', breadcrumbs: [{ title: 'App settings', href: '/setting/settings' }] }];
