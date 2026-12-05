import { Link, router, usePage } from '@inertiajs/react';
import { PlusIcon } from 'lucide-react';

import {
    ChoiceSelect,
    confirmThen,
    Pager,
    SearchForm,
    SortButton,
    useListVisit,
    useSelection,
} from '@/components/resource-list';
import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/AppLayout';
import type { ListQuery, Paginated, Role, User } from '@/types';

interface Props {
    users: Paginated<User>;
    query: ListQuery;
    roles: Role[];
}

const trashedChoices = [
    { value: '', label: 'Active users' },
    { value: 'with', label: 'Active and deleted' },
    { value: 'only', label: 'Deleted users' },
];

export default function Index({ users, query, roles }: Props) {
    const { auth, features } = usePage().props;
    const can = (permission: string) => auth.permissions.includes(permission);
    const { selected, toggle, clear } = useSelection();
    const list = useListVisit('/setting/users', query, users.per_page, clear);

    const roleChoices = [
        { value: '', label: 'Any role' },
        ...roles.map((role) => ({ value: role.name, label: role.name })),
    ];

    return (
        <Card>
            <CardHeader className="flex flex-row items-start justify-between gap-4">
                <div className="flex flex-col gap-1.5">
                    <CardTitle>Users</CardTitle>
                    <CardDescription>Manage who can sign in and which role they hold.</CardDescription>
                </div>
                {can('user.create') && (
                    <Link href="/setting/users/create" className={buttonVariants({ size: 'sm' })}>
                        <PlusIcon />
                        New user
                    </Link>
                )}
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
                <div className="flex flex-wrap items-center gap-2">
                    <SearchForm
                        value={query.filter?.search ?? ''}
                        placeholder="Search by name or email"
                        onSearch={(search) => list({ filter: { search } })}
                    />
                    <ChoiceSelect
                        label="Role"
                        value={query.filter?.role ?? ''}
                        choices={roleChoices}
                        onChange={(role) => list({ filter: { role } })}
                    />
                    <ChoiceSelect
                        label="Status"
                        value={query.filter?.trashed ?? ''}
                        choices={trashedChoices}
                        onChange={(trashed) => list({ filter: { trashed } })}
                    />
                    {can('user.delete') && selected.length > 0 && (
                        <Button
                            variant="destructive"
                            size="sm"
                            onClick={() =>
                                confirmThen(`Delete ${selected.length} users?`, () =>
                                    router.post(
                                        '/setting/users/bulk-delete',
                                        { ids: selected },
                                        { preserveScroll: true },
                                    ),
                                )
                            }
                        >
                            Delete {selected.length} selected
                        </Button>
                    )}
                </div>

                <Table>
                    <TableHeader>
                        <TableRow>
                            {can('user.delete') && <TableHead className="w-8" />}
                            <TableHead className="w-12">No</TableHead>
                            <TableHead>
                                <SortButton
                                    column="name"
                                    label="Name"
                                    sort={query.sort}
                                    onSort={(sort) => list({ sort })}
                                />
                            </TableHead>
                            <TableHead>
                                <SortButton
                                    column="email"
                                    label="Email"
                                    sort={query.sort}
                                    onSort={(sort) => list({ sort })}
                                />
                            </TableHead>
                            <TableHead>Role</TableHead>
                            <TableHead />
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {users.items.length === 0 && (
                            <TableRow>
                                <TableCell colSpan={6} className="text-center text-muted-foreground">
                                    No users found.
                                </TableCell>
                            </TableRow>
                        )}
                        {users.items.map((user) => (
                            <TableRow key={user.id}>
                                {can('user.delete') && (
                                    <TableCell>
                                        {user.deleted_at === null && user.id !== auth.user?.id && (
                                            <Checkbox
                                                aria-label={`Select ${user.name}`}
                                                checked={selected.includes(user.id)}
                                                onCheckedChange={(checked) => toggle(user.id, checked)}
                                            />
                                        )}
                                    </TableCell>
                                )}
                                <TableCell>{user.order_no}</TableCell>
                                <TableCell className="font-medium">
                                    {user.name}
                                    {user.deleted_at !== null && (
                                        <Badge variant="secondary" className="ml-2">
                                            Deleted
                                        </Badge>
                                    )}
                                </TableCell>
                                <TableCell>{user.email}</TableCell>
                                <TableCell>{user.roles?.map((role) => role.name).join(', ') || '—'}</TableCell>
                                <TableCell className="text-right">
                                    {user.deleted_at === null ? (
                                        <>
                                            {can('user.update') && (
                                                <Link
                                                    href={`/setting/users/${user.id}/edit`}
                                                    className={buttonVariants({ variant: 'ghost', size: 'sm' })}
                                                >
                                                    Edit
                                                </Link>
                                            )}
                                            {features.twoFactor &&
                                                can('user.update') &&
                                                user.two_factor_confirmed_at !== null && (
                                                    <Button
                                                        variant="ghost"
                                                        size="sm"
                                                        onClick={() =>
                                                            confirmThen(
                                                                `Reset two-factor authentication for ${user.name}? They will sign in with their password alone until they enroll again.`,
                                                                () =>
                                                                    router.post(
                                                                        `/setting/users/${user.id}/two-factor-reset`,
                                                                        {},
                                                                        { preserveScroll: true },
                                                                    ),
                                                            )
                                                        }
                                                    >
                                                        Reset 2FA
                                                    </Button>
                                                )}
                                            {can('user.delete') && user.id !== auth.user?.id && (
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    onClick={() =>
                                                        confirmThen(`Delete ${user.name}?`, () =>
                                                            router.delete(`/setting/users/${user.id}`, {
                                                                preserveScroll: true,
                                                            }),
                                                        )
                                                    }
                                                >
                                                    Delete
                                                </Button>
                                            )}
                                        </>
                                    ) : (
                                        can('user.delete') && (
                                            <Button
                                                variant="ghost"
                                                size="sm"
                                                onClick={() =>
                                                    router.post(
                                                        `/setting/users/${user.id}/restore`,
                                                        {},
                                                        { preserveScroll: true },
                                                    )
                                                }
                                            >
                                                Restore
                                            </Button>
                                        )
                                    )}
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>

                <Pager page={users} onPage={(page) => list({ page })} />
            </CardContent>
        </Card>
    );
}

Index.layout = [AppLayout, { title: 'Users', breadcrumbs: [{ title: 'Setting' }] }];
