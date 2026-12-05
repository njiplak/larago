import { Link, usePage } from '@inertiajs/react';
import {
    ActivityIcon,
    BellIcon,
    ChartColumnIcon,
    EllipsisIcon,
    FolderKanbanIcon,
    LayoutDashboardIcon,
    ListTodoIcon,
    LogOutIcon,
    type LucideIcon,
    SearchIcon,
    KeyRoundIcon,
    ShieldCheckIcon,
    SlidersHorizontalIcon,
    UserRoundCogIcon,
    UserRoundIcon,
    UsersIcon,
} from 'lucide-react';
import { useRef, useState } from 'react';

import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuGroup,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Kbd } from '@/components/ui/kbd';
import {
    Sidebar,
    SidebarContent,
    SidebarFooter,
    SidebarGroup,
    SidebarHeader,
    SidebarInput,
    SidebarMenu,
    SidebarMenuBadge,
    SidebarMenuButton,
    SidebarMenuItem,
    SidebarRail,
    SidebarSeparator,
} from '@/components/ui/sidebar';
import { useFocusShortcut } from '@/hooks/use-focus-shortcut';

interface NavItem {
    title: string;
    icon: LucideIcon;
    href?: string;
    permission?: string;
}

const primary: NavItem[] = [
    { title: 'Dashboard', icon: LayoutDashboardIcon, href: '/dashboard' },
    { title: 'Projects', icon: FolderKanbanIcon },
    { title: 'Tasks', icon: ListTodoIcon },
    { title: 'Team', icon: UsersIcon },
    { title: 'Reports', icon: ChartColumnIcon },
];

const secondary: NavItem[] = [
    { title: 'Users', icon: UserRoundCogIcon, href: '/setting/users', permission: 'user.view' },
    { title: 'Roles', icon: ShieldCheckIcon, href: '/setting/roles', permission: 'role.view' },
    { title: 'Permissions', icon: KeyRoundIcon, href: '/setting/permissions', permission: 'permission.view' },
    { title: 'App settings', icon: SlidersHorizontalIcon, href: '/setting/settings', permission: 'setting.view' },
    { title: 'Activity', icon: ActivityIcon, href: '/setting/activities', permission: 'activity.view' },
    { title: 'Profile settings', icon: UserRoundIcon, href: '/settings/profile' },
];

export function AppSidebar() {
    const { name, auth } = usePage().props;
    const { url } = usePage();
    const user = auth.user;
    const [query, setQuery] = useState('');
    const findRef = useRef<HTMLInputElement>(null);

    useFocusShortcut('f', findRef);

    const matches = (item: NavItem) =>
        (item.permission === undefined || auth.permissions.includes(item.permission)) &&
        item.title.toLowerCase().includes(query.trim().toLowerCase());
    const primaryMatches = primary.filter(matches);
    const secondaryMatches = secondary.filter(matches);

    return (
        <Sidebar collapsible="icon">
            <SidebarHeader className="gap-3">
                <SidebarMenu>
                    <SidebarMenuItem>
                        <SidebarMenuButton size="lg" render={<Link href="/dashboard" />}>
                            <div className="flex aspect-square size-8 items-center justify-center rounded-full bg-sidebar-primary text-sm font-semibold text-sidebar-primary-foreground">
                                {name.charAt(0)}
                            </div>
                            <span className="truncate font-semibold">{name}</span>
                            <Badge variant="secondary">Hobby</Badge>
                        </SidebarMenuButton>
                    </SidebarMenuItem>
                </SidebarMenu>
                <div className="relative group-data-[collapsible=icon]:hidden">
                    <SearchIcon className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
                    <SidebarInput
                        ref={findRef}
                        value={query}
                        onChange={(event) => setQuery(event.target.value)}
                        onKeyDown={(event) => {
                            if (event.key === 'Escape') {
                                setQuery('');
                                event.currentTarget.blur();
                            }
                        }}
                        placeholder="Find…"
                        aria-label="Find in navigation"
                        className="h-9 px-8"
                    />
                    <Kbd className="absolute top-1/2 right-2 -translate-y-1/2 border bg-background">F</Kbd>
                </div>
            </SidebarHeader>

            <SidebarContent>
                {primaryMatches.length > 0 && (
                    <SidebarGroup>
                        <NavItems items={primaryMatches} url={url} />
                    </SidebarGroup>
                )}
                {primaryMatches.length > 0 && secondaryMatches.length > 0 && <SidebarSeparator />}
                {secondaryMatches.length > 0 && (
                    <SidebarGroup>
                        <NavItems items={secondaryMatches} url={url} />
                    </SidebarGroup>
                )}
                {primaryMatches.length + secondaryMatches.length === 0 && (
                    <p className="px-4 py-2 text-sm text-muted-foreground">No matches for “{query.trim()}”.</p>
                )}
            </SidebarContent>

            {user && (
                <SidebarFooter>
                    <SidebarMenu>
                        <SidebarMenuItem className="flex items-center gap-1">
                            <DropdownMenu>
                                <DropdownMenuTrigger
                                    render={<SidebarMenuButton size="lg" className="data-open:bg-sidebar-accent" />}
                                >
                                    <UserAvatar name={user.name} src={auth.avatar} />
                                    <span className="truncate font-medium">{user.name}</span>
                                    <EllipsisIcon className="ml-auto text-muted-foreground" />
                                </DropdownMenuTrigger>
                                <DropdownMenuContent side="top" align="end" className="min-w-56">
                                    <DropdownMenuGroup>
                                        <DropdownMenuLabel className="flex items-center gap-2 text-foreground">
                                            <UserAvatar name={user.name} src={auth.avatar} />
                                            <div className="grid text-sm leading-tight">
                                                <span className="truncate font-medium">{user.name}</span>
                                                <span className="truncate text-xs text-muted-foreground">
                                                    {user.email}
                                                </span>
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
                            <NotificationsMenu />
                        </SidebarMenuItem>
                    </SidebarMenu>
                </SidebarFooter>
            )}
            <SidebarRail />
        </Sidebar>
    );
}

function NavItems({ items, url }: { items: NavItem[]; url: string }) {
    return (
        <SidebarMenu>
            {items.map((item) => (
                <SidebarMenuItem key={item.title}>
                    <SidebarMenuButton
                        tooltip={item.title}
                        isActive={item.href !== undefined && url.startsWith(item.href)}
                        render={item.href ? <Link href={item.href} /> : undefined}
                    >
                        <item.icon />
                        <span>{item.title}</span>
                    </SidebarMenuButton>
                    {!item.href && <SidebarMenuBadge>Soon</SidebarMenuBadge>}
                </SidebarMenuItem>
            ))}
        </SidebarMenu>
    );
}

function NotificationsMenu() {
    return (
        <DropdownMenu>
            <DropdownMenuTrigger
                render={
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label="Notifications"
                        className="shrink-0 rounded-full group-data-[collapsible=icon]:hidden"
                    />
                }
            >
                <BellIcon />
            </DropdownMenuTrigger>
            <DropdownMenuContent side="top" align="end" className="w-64">
                <DropdownMenuGroup>
                    <DropdownMenuLabel>Notifications</DropdownMenuLabel>
                </DropdownMenuGroup>
                <p className="px-2 pt-1 pb-3 text-sm text-muted-foreground">You're all caught up.</p>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}

function UserAvatar({ name, src }: { name: string; src: string }) {
    const initials = name
        .split(' ')
        .map((word) => word.charAt(0))
        .slice(0, 2)
        .join('')
        .toUpperCase();

    return (
        <Avatar>
            {src && <AvatarImage src={src} alt={name} />}
            <AvatarFallback>{initials}</AvatarFallback>
        </Avatar>
    );
}
