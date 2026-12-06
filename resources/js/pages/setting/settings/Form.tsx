import { z } from 'zod';

import { ChoiceSelect } from '@/components/resource-list';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { submit, useAppForm } from '@/hooks/use-app-form';
import AppLayout from '@/layouts/AppLayout';
import type { Setting, SettingType } from '@/types';

interface Props {
    setting?: Setting;
    types: SettingType[];
}

const typeLabels: Record<SettingType, string> = {
    text: 'Text',
    boolean: 'True or false',
    number: 'Number',
    json: 'JSON',
};

const settingSchema = z
    .object({
        key: z.string().trim().min(1, 'Enter a key.').max(255),
        type: z.enum(['text', 'boolean', 'number', 'json']),
        value: z.string(),
        public: z.boolean(),
    })
    .refine((values) => values.value === '' || matchesType(values.type, values.value), {
        message: 'The value must match its type.',
        path: ['value'],
    });

export default function Form({ setting, types }: Props) {
    const form = useAppForm({
        defaultValues: {
            key: setting?.key ?? '',
            type: setting?.type ?? ('text' as SettingType),
            value: setting?.value ?? '',
            public: setting?.public ?? false,
        },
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
                    The application reads the value by its key and type. An empty value counts as unset.
                </CardDescription>
            </CardHeader>
            <CardContent>
                <form.AppForm>
                    <form.Form>
                        <FieldGroup>
                            <form.AppField name="key">
                                {(field) => <field.TextField label="Key" placeholder="app_name" autoComplete="off" />}
                            </form.AppField>
                            <form.AppField name="type">
                                {(field) => (
                                    <Field>
                                        <FieldLabel>Type</FieldLabel>
                                        <ChoiceSelect
                                            label="Type"
                                            value={field.state.value}
                                            choices={types.map((type) => ({ value: type, label: typeLabels[type] }))}
                                            onChange={(type) => field.handleChange(type as SettingType)}
                                        />
                                    </Field>
                                )}
                            </form.AppField>
                            <form.Subscribe selector={(state) => state.values.type}>
                                {(type) => (
                                    <form.AppField name="value">
                                        {(field) =>
                                            type === 'boolean' ? (
                                                <Field data-invalid={!field.state.meta.isValid}>
                                                    <FieldLabel>Value</FieldLabel>
                                                    <ChoiceSelect
                                                        label="Value"
                                                        value={field.state.value}
                                                        choices={[
                                                            { value: '', label: 'Unset' },
                                                            { value: 'true', label: 'True' },
                                                            { value: 'false', label: 'False' },
                                                        ]}
                                                        onChange={(value) => field.handleChange(value)}
                                                    />
                                                    {!field.state.meta.isValid && (
                                                        <FieldError
                                                            errors={field.state.meta.errors.map((error) => ({
                                                                message:
                                                                    typeof error === 'string' ? error : error?.message,
                                                            }))}
                                                        />
                                                    )}
                                                </Field>
                                            ) : (
                                                <field.TextField
                                                    label="Value"
                                                    autoComplete="off"
                                                    inputMode={type === 'number' ? 'decimal' : undefined}
                                                    placeholder={type === 'json' ? '{"key": "value"}' : undefined}
                                                    className={type === 'json' ? 'font-mono' : undefined}
                                                />
                                            )
                                        }
                                    </form.AppField>
                                )}
                            </form.Subscribe>
                            <form.AppField name="public">
                                {(field) => (
                                    <field.CheckboxField label="Public: share it with every page, even for guests" />
                                )}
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

function matchesType(type: SettingType, value: string) {
    switch (type) {
        case 'boolean':
            return value === 'true' || value === 'false';
        case 'number':
            return value.trim() !== '' && !Number.isNaN(Number(value));
        case 'json':
            try {
                JSON.parse(value);

                return true;
            } catch {
                return false;
            }
        default:
            return true;
    }
}

Form.layout = [AppLayout, { title: 'Setting', breadcrumbs: [{ title: 'App settings', href: '/setting/settings' }] }];
