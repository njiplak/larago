import { Link, router, usePage } from '@inertiajs/react';
import { PlusIcon } from 'lucide-react';

import { confirmThen, Pager, SearchForm, SortButton, useListVisit, useSelection } from '@/components/resource-list';
import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/AppLayout';
import type { ListQuery, Paginated, Permission } from '@/types';

interface Props {
    permissions: Paginated<Permission>;
    query: ListQuery;
    guarded: string[];
}

export default function Index({ permissions, query, guarded }: Props) {
    const { auth } = usePage().props;
    const can = (permission: string) => auth.permissions.includes(permission);
    const { selected, toggle, clear } = useSelection();
    const list = useListVisit('/setting/permissions', query, permissions.per_page, clear);

    return (
        <Card>
            <CardHeader className="flex flex-row items-start justify-between gap-4">
                <div className="flex flex-col gap-1.5">
                    <CardTitle>Permissions</CardTitle>
                    <CardDescription>
                        Permissions are named module.action. Those marked as route guards come from the seeder.
                    </CardDescription>
                </div>
                {can('permission.create') && (
                    <Link href="/setting/permissions/create" className={buttonVariants({ size: 'sm' })}>
                        <PlusIcon />
                        New permission
                    </Link>
                )}
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
                <div className="flex items-center gap-2">
                    <SearchForm
                        value={query.filter?.search ?? ''}
                        placeholder="Search permissions"
                        onSearch={(search) => list({ filter: { search } })}
                    />
                    {can('permission.delete') && selected.length > 0 && (
                        <Button
                            variant="destructive"
                            size="sm"
                            onClick={() =>
                                confirmThen(`Delete ${selected.length} permissions?`, () =>
                                    router.post(
                                        '/setting/permissions/bulk-delete',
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
                            {can('permission.delete') && <TableHead className="w-8" />}
                            <TableHead className="w-12">No</TableHead>
                            <TableHead>
                                <SortButton
                                    column="name"
                                    label="Name"
                                    sort={query.sort}
                                    onSort={(sort) => list({ sort })}
                                />
                            </TableHead>
                            <TableHead />
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {permissions.items.length === 0 && (
                            <TableRow>
                                <TableCell colSpan={4} className="text-center text-muted-foreground">
                                    No permissions found.
                                </TableCell>
                            </TableRow>
                        )}
                        {permissions.items.map((permission) => {
                            const isGuard = guarded.includes(permission.name);

                            return (
                                <TableRow key={permission.id}>
                                    {can('permission.delete') && (
                                        <TableCell>
                                            {!isGuard && (
                                                <Checkbox
                                                    aria-label={`Select ${permission.name}`}
                                                    checked={selected.includes(permission.id)}
                                                    onCheckedChange={(checked) => toggle(permission.id, checked)}
                                                />
                                            )}
                                        </TableCell>
                                    )}
                                    <TableCell>{permission.order_no}</TableCell>
                                    <TableCell className="font-medium">
                                        {permission.name}
                                        {isGuard && (
                                            <Badge variant="secondary" className="ml-2">
                                                Route guard
                                            </Badge>
                                        )}
                                    </TableCell>
                                    <TableCell className="text-right">
                                        {!isGuard && can('permission.update') && (
                                            <Link
                                                href={`/setting/permissions/${permission.id}/edit`}
                                                className={buttonVariants({ variant: 'ghost', size: 'sm' })}
                                            >
                                                Edit
                                            </Link>
                                        )}
                                        {!isGuard && can('permission.delete') && (
                                            <Button
                                                variant="ghost"
                                                size="sm"
                                                onClick={() =>
                                                    confirmThen(`Delete the ${permission.name} permission?`, () =>
                                                        router.delete(`/setting/permissions/${permission.id}`, {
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
                            );
                        })}
                    </TableBody>
                </Table>

                <Pager page={permissions} onPage={(page) => list({ page })} />
            </CardContent>
        </Card>
    );
}

Index.layout = [AppLayout, { title: 'Permissions', breadcrumbs: [{ title: 'Setting' }] }];
