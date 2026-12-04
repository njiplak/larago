import { z } from 'zod';

import { FieldGroup } from '@/components/ui/field';
import { submit, useAppForm } from '@/hooks/use-app-form';
import AuthLayout from '@/layouts/AuthLayout';

const schema = z.object({
    password: z.string().min(1, 'Enter your password.'),
});

export default function ConfirmPassword() {
    const form = useAppForm({
        defaultValues: { password: '' },
        validators: { onSubmit: schema },
        onSubmit: ({ formApi }) => submit(formApi, 'post', '/confirm-password'),
    });

    return (
        <AuthLayout
            title="Confirm your password"
            description="This is a secure area of the application. Please confirm your password before continuing."
        >
            <form.AppForm>
                <form.Form>
                    <FieldGroup>
                        <form.AppField name="password">
                            {(field) => (
                                <field.TextField
                                    label="Password"
                                    type="password"
                                    autoComplete="current-password"
                                    autoFocus
                                />
                            )}
                        </form.AppField>
                        <form.SubmitButton>Confirm password</form.SubmitButton>
                    </FieldGroup>
                </form.Form>
            </form.AppForm>
        </AuthLayout>
    );
}
