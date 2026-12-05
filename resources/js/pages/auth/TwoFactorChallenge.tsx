import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { FieldGroup } from '@/components/ui/field';
import { submit, useAppForm } from '@/hooks/use-app-form';
import AuthLayout from '@/layouts/AuthLayout';

export default function TwoFactorChallenge() {
    const [usingRecoveryCode, setUsingRecoveryCode] = useState(false);

    const form = useAppForm({
        defaultValues: { code: '', recovery_code: '' },
        onSubmit: ({ formApi }) => submit(formApi, 'post', '/two-factor-challenge'),
    });

    const toggle = () => {
        form.reset();
        setUsingRecoveryCode(!usingRecoveryCode);
    };

    return (
        <AuthLayout
            title="Two-factor authentication"
            description={
                usingRecoveryCode
                    ? 'Enter one of your emergency recovery codes.'
                    : 'Enter the six-digit code from your authenticator app.'
            }
        >
            <form.AppForm>
                <form.Form>
                    <FieldGroup>
                        {usingRecoveryCode ? (
                            <form.AppField name="recovery_code">
                                {(field) => (
                                    <field.TextField label="Recovery code" autoComplete="one-time-code" autoFocus />
                                )}
                            </form.AppField>
                        ) : (
                            <form.AppField name="code">
                                {(field) => (
                                    <field.TextField
                                        label="Code"
                                        inputMode="numeric"
                                        autoComplete="one-time-code"
                                        maxLength={6}
                                        autoFocus
                                    />
                                )}
                            </form.AppField>
                        )}
                        <form.SubmitButton>Continue</form.SubmitButton>
                        <Button type="button" variant="link" onClick={toggle}>
                            {usingRecoveryCode ? 'Use an authentication code' : 'Use a recovery code'}
                        </Button>
                    </FieldGroup>
                </form.Form>
            </form.AppForm>
        </AuthLayout>
    );
}
