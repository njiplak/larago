import { Link, usePage } from '@inertiajs/react';
import {
    ChartColumnIcon,
    ChevronsUpDownIcon,
    FolderKanbanIcon,
    LayoutDashboardIcon,
    ListTodoIcon,
    LogOutIcon,
    UserRoundIcon,
    UsersIcon,
} from 'lucide-react';

import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuGroup,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
    Sidebar,
    SidebarContent,
    SidebarFooter,
    SidebarGroup,
    SidebarGroupLabel,
    SidebarHeader,
    SidebarMenu,
    SidebarMenuBadge,
    SidebarMenuButton,
    SidebarMenuItem,
    SidebarRail,
} from '@/components/ui/sidebar';

const workspace = [
    { title: 'Projects', icon: FolderKanbanIcon },
    { title: 'Tasks', icon: ListTodoIcon },
    { title: 'Team', icon: UsersIcon },
    { title: 'Reports', icon: ChartColumnIcon },
];

// Mock: auth.user stays null until sessions.Store really logs users in...
const demoUser = { name: 'Demo User', email: 'demo@example.com' };

export function AppSidebar() {
    const { name, auth } = usePage().props;
    const { url } = usePage();
    const user = auth.user ?? demoUser;

    return (
        <Sidebar collapsible="icon">
            <SidebarHeader>
                <SidebarMenu>
                    <SidebarMenuItem>
                        <SidebarMenuButton size="lg" render={<Link href="/dashboard" />}>
                            <div className="flex aspect-square size-8 items-center justify-center rounded-lg bg-sidebar-primary text-sm font-semibold text-sidebar-primary-foreground">
                                {name.charAt(0)}
                            </div>
                            <span className="font-semibold">{name}</span>
                        </SidebarMenuButton>
                    </SidebarMenuItem>
                </SidebarMenu>
            </SidebarHeader>

            <SidebarContent>
                <SidebarGroup>
                    <SidebarGroupLabel>Platform</SidebarGroupLabel>
                    <SidebarMenu>
                        <SidebarMenuItem>
                            <SidebarMenuButton
                                tooltip="Dashboard"
                                isActive={url.startsWith('/dashboard')}
                                render={<Link href="/dashboard" />}
                            >
                                <LayoutDashboardIcon />
                                <span>Dashboard</span>
                            </SidebarMenuButton>
                        </SidebarMenuItem>
                    </SidebarMenu>
                </SidebarGroup>

                <SidebarGroup>
                    <SidebarGroupLabel>Workspace</SidebarGroupLabel>
                    <SidebarMenu>
                        {workspace.map((item) => (
                            <SidebarMenuItem key={item.title}>
                                <SidebarMenuButton tooltip={item.title}>
                                    <item.icon />
                                    <span>{item.title}</span>
                                </SidebarMenuButton>
                                <SidebarMenuBadge>Soon</SidebarMenuBadge>
                            </SidebarMenuItem>
                        ))}
                    </SidebarMenu>
                </SidebarGroup>

                <SidebarGroup>
                    <SidebarGroupLabel>Account</SidebarGroupLabel>
                    <SidebarMenu>
                        <SidebarMenuItem>
                            <SidebarMenuButton
                                tooltip="Profile settings"
                                isActive={url.startsWith('/settings')}
                                render={<Link href="/settings/profile" />}
                            >
                                <UserRoundIcon />
                                <span>Profile settings</span>
                            </SidebarMenuButton>
                        </SidebarMenuItem>
                    </SidebarMenu>
                </SidebarGroup>
            </SidebarContent>

            <SidebarFooter>
                <SidebarMenu>
                    <SidebarMenuItem>
                        <DropdownMenu>
                            <DropdownMenuTrigger
                                render={<SidebarMenuButton size="lg" className="data-open:bg-sidebar-accent" />}
                            >
                                <UserAvatar name={user.name} />
                                <div className="grid flex-1 text-left text-sm leading-tight">
                                    <span className="truncate font-medium">{user.name}</span>
                                    <span className="truncate text-xs text-muted-foreground">{user.email}</span>
                                </div>
                                <ChevronsUpDownIcon className="ml-auto" />
                            </DropdownMenuTrigger>
                            <DropdownMenuContent side="top" align="end" className="min-w-56">
                                <DropdownMenuGroup>
                                    <DropdownMenuLabel className="flex items-center gap-2 text-foreground">
                                        <UserAvatar name={user.name} />
                                        <div className="grid text-sm leading-tight">
                                            <span className="truncate font-medium">{user.name}</span>
                                            <span className="truncate text-xs text-muted-foreground">{user.email}</span>
                                        </div>
                                    </DropdownMenuLabel>
                                </DropdownMenuGroup>
                                <DropdownMenuSeparator />
                                <DropdownMenuItem render={<Link href="/settings/profile" />}>
                                    <UserRoundIcon />
                                    Profile settings
                                </DropdownMenuItem>
                                <DropdownMenuSeparator />
                                <DropdownMenuItem
                                    render={<Link href="/logout" method="post" as="button" className="w-full" />}
                                >
                                    <LogOutIcon />
                                    Log out
                                </DropdownMenuItem>
                            </DropdownMenuContent>
                        </DropdownMenu>
                    </SidebarMenuItem>
                </SidebarMenu>
            </SidebarFooter>
            <SidebarRail />
        </Sidebar>
    );
}

function UserAvatar({ name }: { name: string }) {
    const initials = name
        .split(' ')
        .map((word) => word.charAt(0))
        .slice(0, 2)
        .join('')
        .toUpperCase();

    return (
        <Avatar className="rounded-lg after:rounded-lg">
            <AvatarFallback className="rounded-lg">{initials}</AvatarFallback>
        </Avatar>
    );
}
