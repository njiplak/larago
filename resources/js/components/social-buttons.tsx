import { usePage } from '@inertiajs/react';

import { buttonVariants } from '@/components/ui/button';
import { FieldSeparator } from '@/components/ui/field';

const labels: Record<string, string> = { github: 'GitHub', google: 'Google', microsoft: 'Microsoft' };

/**
 * A "Continue with" link for each provider whose client ID and secret are set. They're plain links, since
 * the provider's login page is outside the app.
 */
export function SocialButtons() {
    const providers = usePage().props.features.social;
    if (providers.length === 0) {
        return null;
    }

    return (
        <>
            <div className="flex flex-col gap-2">
                {providers.map((provider) => (
                    <a
                        key={provider}
                        href={`/auth/${provider}/redirect`}
                        className={buttonVariants({ variant: 'outline', className: 'w-full' })}
                    >
                        Continue with {labels[provider] ?? provider}
                    </a>
                ))}
            </div>
            <FieldSeparator>or</FieldSeparator>
        </>
    );
}
