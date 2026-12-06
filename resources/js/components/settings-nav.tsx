import { Link, usePage } from '@inertiajs/react';

import { buttonVariants } from '@/components/ui/button';
import { cn } from '@/lib/utils';

/** The tabs across the top of the signed-in user's own settings pages. */
export function SettingsNav() {
    const { url, props } = usePage();
    const tabs = [
        { title: 'Profile', href: '/settings/profile' },
        { title: 'Security', href: '/settings/security' },
        { title: 'API tokens', href: '/settings/api-tokens' },
        ...(props.features.twoFactor ? [{ title: 'Two-factor', href: '/settings/two-factor' }] : []),
    ];

    return (
        <nav aria-label="Settings" className="flex flex-wrap gap-1">
            {tabs.map((tab) => (
                <Link
                    key={tab.href}
                    href={tab.href}
                    aria-current={url.startsWith(tab.href) ? 'page' : undefined}
                    className={cn(
                        buttonVariants({ variant: 'ghost', size: 'sm' }),
                        url.startsWith(tab.href) && 'bg-muted text-foreground',
                    )}
                >
                    {tab.title}
                </Link>
            ))}
        </nav>
    );
}
