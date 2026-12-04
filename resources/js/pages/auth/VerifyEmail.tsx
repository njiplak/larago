import { Form, Link } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';
import AuthLayout from '@/layouts/AuthLayout';

interface Props {
    email: string;
}

export default function VerifyEmail({ email }: Props) {
    return (
        <AuthLayout
            title="Verify your email"
            description={`We sent a verification link to ${email}. Click it to finish setting up your account.`}
        >
            <div className="flex flex-col gap-3">
                <Form action="/email/verification-notification" method="post">
                    {({ processing }) => (
                        <Button type="submit" className="w-full" disabled={processing}>
                            {processing && <Spinner />}
                            Resend verification email
                        </Button>
                    )}
                </Form>
                <Link
                    href="/logout"
                    method="post"
                    as="button"
                    className={buttonVariants({ variant: 'ghost', className: 'w-full' })}
                >
                    Log out
                </Link>
            </div>
        </AuthLayout>
    );
}
