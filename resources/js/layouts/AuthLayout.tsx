import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { AuthShowcase } from '@/components/auth-showcase';

interface Props {
    title: string;
    description: string;
    children: ReactNode;
}

export default function AuthLayout({ title, description, children }: Props) {
    const { name } = usePage().props;

    return (
        <main className="grid min-h-svh bg-background lg:grid-cols-[1.1fr_1fr]">
            <AuthShowcase />
            <section className="flex items-center justify-center px-6 py-12 sm:px-10">
                <div className="flex w-full max-w-sm flex-col gap-8">
                    <header className="flex flex-col items-center gap-2 text-center duration-500 ease-out-quint animate-in fill-mode-both fade-in motion-safe:slide-in-from-bottom-2">
                        <Link
                            href="/"
                            aria-label={name}
                            className="mb-4 flex size-12 items-center justify-center rounded-xl bg-primary text-lg font-semibold text-primary-foreground lg:hidden"
                        >
                            {name.charAt(0)}
                        </Link>
                        <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
                        <p className="text-sm text-balance text-muted-foreground">{description}</p>
                    </header>
                    <div className="delay-60 duration-500 ease-out-quint animate-in fill-mode-both fade-in motion-safe:slide-in-from-bottom-1">
                        {children}
                    </div>
                </div>
            </section>
        </main>
    );
}
