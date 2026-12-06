import { Link, usePage } from '@inertiajs/react';

import { buttonVariants } from '@/components/ui/button';

export default function Home() {
    const { auth, features } = usePage().props;
    const { user } = auth;

    return (
        <main className="flex min-h-screen flex-col items-center justify-center gap-6 bg-background px-6 text-center">
            <h1 className="text-4xl font-semibold tracking-tight text-foreground sm:text-5xl">Larago Starter Pack</h1>
            <nav className="flex gap-2">
                {user ? (
                    <Link href="/logout" method="post" as="button" className={buttonVariants({ variant: 'outline' })}>
                        Log out
                    </Link>
                ) : (
                    <>
                        <Link href="/login" className={buttonVariants({ variant: 'outline' })}>
                            Log in
                        </Link>
                        {features.registration === 'open' && (
                            <Link href="/register" className={buttonVariants()}>
                                Register
                            </Link>
                        )}
                    </>
                )}
            </nav>
        </main>
    );
}
