import { Link, router, usePage } from '@inertiajs/react';
import { PlusIcon } from 'lucide-react';

import { confirmThen, Pager, SearchForm, SortButton, useListVisit, useSelection } from '@/components/resource-list';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/AppLayout';
import type { ListQuery, Paginated, Role } from '@/types';

interface Props {
    roles: Paginated<Role>;
    query: ListQuery;
}

export default function Index({ roles, query }: Props) {
    const { permissions } = usePage().props.auth;
    const can = (permission: string) => permissions.includes(permission);
    const { selected, toggle, clear } = useSelection();
    const list = useListVisit('/setting/roles', query, roles.per_page, clear);

    return (
        <Card>
            <CardHeader className="flex flex-row items-start justify-between gap-4">
                <div className="flex flex-col gap-1.5">
                    <CardTitle>Roles</CardTitle>
                    <CardDescription>Group permissions into roles and assign them to users.</CardDescription>
                </div>
                {can('role.create') && (
                    <Link href="/setting/roles/create" className={buttonVariants({ size: 'sm' })}>
                        <PlusIcon />
                        New role
                    </Link>
                )}
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
                <div className="flex items-center gap-2">
                    <SearchForm
                        value={query.filter?.search ?? ''}
                        placeholder="Search roles"
                        onSearch={(search) => list({ filter: { search } })}
                    />
                    {can('role.delete') && selected.length > 0 && (
                        <Button
                            variant="destructive"
                            size="sm"
                            onClick={() =>
                                confirmThen(`Delete ${selected.length} roles?`, () =>
                                    router.post(
                                        '/setting/roles/bulk-delete',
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
                            {can('role.delete') && <TableHead className="w-8" />}
                            <TableHead className="w-12">No</TableHead>
                            <TableHead>
                                <SortButton
                                    column="name"
                                    label="Name"
                                    sort={query.sort}
                                    onSort={(sort) => list({ sort })}
                                />
                            </TableHead>
                            <TableHead>Permissions</TableHead>
                            <TableHead />
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {roles.items.length === 0 && (
                            <TableRow>
                                <TableCell colSpan={5} className="text-center text-muted-foreground">
                                    No roles found.
                                </TableCell>
                            </TableRow>
                        )}
                        {roles.items.map((role) => (
                            <TableRow key={role.id}>
                                {can('role.delete') && (
                                    <TableCell>
                                        <Checkbox
                                            aria-label={`Select ${role.name}`}
                                            checked={selected.includes(role.id)}
                                            onCheckedChange={(checked) => toggle(role.id, checked)}
                                        />
                                    </TableCell>
                                )}
                                <TableCell>{role.order_no}</TableCell>
                                <TableCell className="font-medium">{role.name}</TableCell>
                                <TableCell>{role.permissions?.length ?? 0}</TableCell>
                                <TableCell className="text-right">
                                    {can('role.update') && (
                                        <Link
                                            href={`/setting/roles/${role.id}/edit`}
                                            className={buttonVariants({ variant: 'ghost', size: 'sm' })}
                                        >
                                            Edit
                                        </Link>
                                    )}
                                    {can('role.delete') && (
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            onClick={() =>
                                                confirmThen(`Delete the ${role.name} role?`, () =>
                                                    router.delete(`/setting/roles/${role.id}`, {
                                                        preserveScroll: true,
                                                    }),
                                                )
                                            }
                                        >
                                            Delete
                                        </Button>
                                    )}
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>

                <Pager page={roles} onPage={(page) => list({ page })} />
            </CardContent>
        </Card>
    );
}

Index.layout = [AppLayout, { title: 'Roles', breadcrumbs: [{ title: 'Setting' }] }];
