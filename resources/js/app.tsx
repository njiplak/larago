import '../css/app.css';
import { createInertiaApp, router } from '@inertiajs/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { type ReactNode, useState } from 'react';
import { toast } from 'sonner';

import { Toaster } from '@/components/ui/sonner';
import { TooltipProvider } from '@/components/ui/tooltip';

// This entry also renders on the SSR server, which has no document to listen on...
if (typeof window !== 'undefined') {
    router.on('flash', (event) => {
        const { status } = event.detail.flash;
        if (typeof status === 'string') {
            toast.success(status);
        }
    });

    // Refusals from repositories.UserMessageError arrive on the "errors" key, which no form field shows...
    router.on('error', (event) => {
        const refusal = event.detail.errors.errors;
        if (typeof refusal === 'string') {
            toast.error(refusal);
        }
    });
}

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
    withApp: (app) => <Providers>{app}</Providers>,
});

function Providers({ children }: { children: ReactNode }) {
    // One client per app instance, so SSR renders never share a cache between visitors...
    const [queryClient] = useState(() => new QueryClient());

    return (
        <QueryClientProvider client={queryClient}>
            <TooltipProvider>
                {children}
                <Toaster />
            </TooltipProvider>
        </QueryClientProvider>
    );
}
