import { Link } from '@inertiajs/react';
import { Fragment, type ReactNode } from 'react';

import { AppSidebar } from '@/components/app-sidebar';
import {
    Breadcrumb,
    BreadcrumbItem,
    BreadcrumbLink,
    BreadcrumbList,
    BreadcrumbPage,
    BreadcrumbSeparator,
} from '@/components/ui/breadcrumb';
import { Separator } from '@/components/ui/separator';
import { SidebarInset, SidebarProvider, SidebarTrigger } from '@/components/ui/sidebar';

export interface BreadcrumbEntry {
    title: string;
    href?: string;
}

interface Props {
    breadcrumbs?: BreadcrumbEntry[];
    children: ReactNode;
}

/**
 * Pages opt in with `Page.layout = [AppLayout, { breadcrumbs }]`, which makes the layout
 * persistent: the sidebar keeps its open or collapsed state while Inertia swaps pages.
 */
export default function AppLayout({ breadcrumbs = [], children }: Props) {
    return (
        <SidebarProvider>
            <AppSidebar />
            <SidebarInset>
                <header className="flex h-14 shrink-0 items-center gap-2 border-b px-4">
                    <SidebarTrigger className="-ml-1" />
                    <Separator orientation="vertical" className="mr-2 data-[orientation=vertical]:h-4" />
                    <Breadcrumb>
                        <BreadcrumbList>
                            {breadcrumbs.map((crumb, index) => (
                                <Fragment key={crumb.title}>
                                    {index > 0 && <BreadcrumbSeparator />}
                                    <BreadcrumbItem>
                                        {crumb.href && index < breadcrumbs.length - 1 ? (
                                            <BreadcrumbLink render={<Link href={crumb.href} />}>
                                                {crumb.title}
                                            </BreadcrumbLink>
                                        ) : (
                                            <BreadcrumbPage>{crumb.title}</BreadcrumbPage>
                                        )}
                                    </BreadcrumbItem>
                                </Fragment>
                            ))}
                        </BreadcrumbList>
                    </Breadcrumb>
                </header>
                <div className="flex flex-1 flex-col gap-6 p-4 md:p-6">{children}</div>
            </SidebarInset>
        </SidebarProvider>
    );
}
