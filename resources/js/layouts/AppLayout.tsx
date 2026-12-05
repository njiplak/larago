import { Link } from '@inertiajs/react';
import { FolderKanbanIcon, ListTodoIcon, PlusIcon, UserPlusIcon } from 'lucide-react';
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
import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuShortcut,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { SidebarInset, SidebarProvider, SidebarTrigger } from '@/components/ui/sidebar';

export interface BreadcrumbEntry {
    title: string;
    href?: string;
}

interface Props {
    title: string;
    breadcrumbs?: BreadcrumbEntry[];
    children: ReactNode;
}

/**
 * Pages opt in with `Page.layout = [AppLayout, { title, breadcrumbs }]`, which makes the layout
 * persistent: the sidebar keeps its open or collapsed state while Inertia swaps pages.
 */
export default function AppLayout({ title, breadcrumbs = [], children }: Props) {
    return (
        <SidebarProvider>
            <AppSidebar />
            <SidebarInset>
                <header className="grid h-14 shrink-0 grid-cols-[1fr_auto_1fr] items-center gap-4 border-b px-4">
                    <div className="flex min-w-0 items-center gap-2">
                        <SidebarTrigger className="-ml-1" />
                        <Breadcrumb className="hidden sm:block">
                            <BreadcrumbList>
                                {breadcrumbs.map((crumb, index) => (
                                    <Fragment key={crumb.title}>
                                        {index > 0 && <BreadcrumbSeparator />}
                                        <BreadcrumbItem>
                                            {crumb.href ? (
                                                <BreadcrumbLink
                                                    render={<Link href={crumb.href} />}
                                                    className="font-medium text-foreground"
                                                >
                                                    {crumb.title}
                                                </BreadcrumbLink>
                                            ) : (
                                                <BreadcrumbPage className="font-medium">{crumb.title}</BreadcrumbPage>
                                            )}
                                        </BreadcrumbItem>
                                    </Fragment>
                                ))}
                            </BreadcrumbList>
                        </Breadcrumb>
                    </div>
                    <h1 className="truncate text-sm font-medium">{title}</h1>
                    <div className="flex justify-end">
                        <CreateMenu />
                    </div>
                </header>
                <div className="flex flex-1 flex-col gap-6 p-4 md:p-6">{children}</div>
            </SidebarInset>
        </SidebarProvider>
    );
}

function CreateMenu() {
    return (
        <DropdownMenu>
            <DropdownMenuTrigger render={<Button variant="ghost" />}>
                <PlusIcon />
                <span className="hidden sm:inline">Create New</span>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="w-52">
                <DropdownMenuItem disabled>
                    <FolderKanbanIcon />
                    Project
                    <DropdownMenuShortcut>Soon</DropdownMenuShortcut>
                </DropdownMenuItem>
                <DropdownMenuItem disabled>
                    <ListTodoIcon />
                    Task
                    <DropdownMenuShortcut>Soon</DropdownMenuShortcut>
                </DropdownMenuItem>
                <DropdownMenuItem disabled>
                    <UserPlusIcon />
                    Teammate
                    <DropdownMenuShortcut>Soon</DropdownMenuShortcut>
                </DropdownMenuItem>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}
