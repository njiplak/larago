import { Link, router, usePage } from '@inertiajs/react';
import {
    ActivityIcon,
    BellIcon,
    BoxIcon,
    EllipsisIcon,
    KeyRoundIcon,
    LayoutDashboardIcon,
    LogOutIcon,
    type LucideIcon,
    SearchIcon,
    ShieldCheckIcon,
    SlidersHorizontalIcon,
    UserRoundCogIcon,
    UserRoundIcon,
} from 'lucide-react';
import { useRef, useState } from 'react';

import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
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
    SidebarMenuButton,
    SidebarMenuItem,
    SidebarRail,
    SidebarSeparator,
} from '@/components/ui/sidebar';
import { useFocusShortcut } from '@/hooks/use-focus-shortcut';

interface NavItem {
    title: string;
    href: string;
    icon: string;
}

/**
 * The lucide icons modules.Nav may name. Add an icon here when a module uses a new one; an unknown name
 * draws a box. Importing every icon instead would add hundreds of kilobytes to each page.
 */
const icons: Record<string, LucideIcon> = {
    activity: ActivityIcon,
    box: BoxIcon,
    'key-round': KeyRoundIcon,
    'layout-dashboard': LayoutDashboardIcon,
    'shield-check': ShieldCheckIcon,
    'sliders-horizontal': SlidersHorizontalIcon,
    'user-round': UserRoundIcon,
    'user-round-cog': UserRoundCogIcon,
};

const dashboard: NavItem = { title: 'Dashboard', href: '/dashboard', icon: 'layout-dashboard' };
const profile: NavItem = { title: 'Profile settings', href: '/settings/profile', icon: 'user-round' };

/**
 * The sidebar lists the modules in modules.All that the user may view, which the server shares as
 * the navigation prop, between the dashboard and the profile settings.
 */
export function AppSidebar() {
    const { name, auth, navigation } = usePage().props;
    const { url } = usePage();
    const user = auth.user;
    const [query, setQuery] = useState('');
    const findRef = useRef<HTMLInputElement>(null);

    useFocusShortcut('f', findRef);

    const matches = (item: NavItem) => item.title.toLowerCase().includes(query.trim().toLowerCase());
    const primaryMatches = [dashboard, ...navigation.filter((link) => link.group === 'main')].filter(matches);
    const secondaryMatches = [...navigation.filter((link) => link.group === 'admin'), profile].filter(matches);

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
                        isActive={url.startsWith(item.href)}
                        render={<Link href={item.href} />}
                    >
                        <NavIcon name={item.icon} />
                        <span>{item.title}</span>
                    </SidebarMenuButton>
                </SidebarMenuItem>
            ))}
        </SidebarMenu>
    );
}

function NotificationsMenu() {
    const { unread, recent } = usePage().props.notifications;

    return (
        <DropdownMenu>
            <DropdownMenuTrigger
                render={
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label={unread > 0 ? `Notifications, ${unread} unread` : 'Notifications'}
                        className="relative shrink-0 rounded-full group-data-[collapsible=icon]:hidden"
                    />
                }
            >
                <BellIcon />
                {unread > 0 && (
                    <span className="absolute -top-0.5 -right-0.5 flex min-w-4 items-center justify-center rounded-full bg-primary px-1 text-[10px] leading-4 font-medium text-primary-foreground tabular-nums">
                        {unread > 9 ? '9+' : unread}
                    </span>
                )}
            </DropdownMenuTrigger>
            <DropdownMenuContent side="top" align="end" className="w-80">
                <DropdownMenuGroup>
                    <DropdownMenuLabel className="flex items-center justify-between text-foreground">
                        Notifications
                        {unread > 0 && (
                            <button
                                type="button"
                                className="text-xs font-normal text-muted-foreground hover:text-foreground"
                                onClick={() => router.post('/notifications/read-all', {}, { preserveScroll: true })}
                            >
                                Mark all as read
                            </button>
                        )}
                    </DropdownMenuLabel>
                </DropdownMenuGroup>
                {recent.length === 0 && (
                    <p className="px-2 pt-1 pb-3 text-sm text-muted-foreground">You're all caught up.</p>
                )}
                {recent.map((notification) => (
                    <DropdownMenuItem
                        key={notification.id}
                        className="flex flex-col items-start gap-0.5"
                        onClick={() => router.patch(`/notifications/${notification.id}`)}
                    >
                        <span className={notification.read_at === null ? 'font-medium' : 'text-muted-foreground'}>
                            {notification.title}
                        </span>
                        {notification.body && (
                            <span className="line-clamp-2 text-xs text-muted-foreground">{notification.body}</span>
                        )}
                    </DropdownMenuItem>
                ))}
                <DropdownMenuSeparator />
                <DropdownMenuItem render={<Link href="/notifications" />}>See all notifications</DropdownMenuItem>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}

function NavIcon({ name }: { name: string }) {
    const Icon = icons[name] ?? BoxIcon;

    return <Icon />;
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
