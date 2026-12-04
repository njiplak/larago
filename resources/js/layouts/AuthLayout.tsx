import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

interface Props {
    title: string;
    description: string;
    children: ReactNode;
}

export default function AuthLayout({ title, description, children }: Props) {
    const { name } = usePage().props;

    return (
        <main className="flex min-h-svh flex-col items-center justify-center bg-muted p-6 md:p-10">
            <div className="flex w-full max-w-sm flex-col gap-6">
                <Link href="/" className="self-center text-lg font-semibold tracking-tight text-foreground">
                    {name}
                </Link>
                <Card>
                    <CardHeader className="text-center">
                        <CardTitle className="text-xl">{title}</CardTitle>
                        <CardDescription>{description}</CardDescription>
                    </CardHeader>
                    <CardContent>{children}</CardContent>
                </Card>
            </div>
        </main>
    );
}
