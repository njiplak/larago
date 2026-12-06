import { z } from 'zod';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { FieldGroup } from '@/components/ui/field';
import { submit, useAppForm } from '@/hooks/use-app-form';
import AppLayout from '@/layouts/AppLayout';

const invitationSchema = z.object({
    email: z.email('Enter a valid email address.').max(255),
});

export default function Invite() {
    const form = useAppForm({
        defaultValues: { email: '' },
        validators: { onSubmit: invitationSchema },
        onSubmit: ({ formApi }) => submit(formApi, 'post', '/setting/users/invitations'),
    });

    return (
        <Card className="max-w-2xl">
            <CardHeader>
                <CardTitle>Invite someone</CardTitle>
                <CardDescription>
                    Sign-up is invite-only. We'll email a link that lets this address create an account for the next
                    seven days.
                </CardDescription>
            </CardHeader>
            <CardContent>
                <form.AppForm>
                    <form.Form>
                        <FieldGroup>
                            <form.AppField name="email">
                                {(field) => <field.TextField label="Email address" type="email" autoComplete="off" />}
                            </form.AppField>
                            <div>
                                <form.SubmitButton>Send invitation</form.SubmitButton>
                            </div>
                        </FieldGroup>
                    </form.Form>
                </form.AppForm>
            </CardContent>
        </Card>
    );
}

Invite.layout = [AppLayout, { title: 'Invite', breadcrumbs: [{ title: 'Users', href: '/setting/users' }] }];
