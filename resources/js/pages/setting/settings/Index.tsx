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
import type { ListQuery, Paginated, Setting } from '@/types';

interface Props {
    settings: Paginated<Setting>;
    query: ListQuery;
}

const trashedChoices = [
    { value: '', label: 'Active settings' },
    { value: 'with', label: 'Active and deleted' },
    { value: 'only', label: 'Deleted settings' },
];

export default function Index({ settings, query }: Props) {
    const { auth } = usePage().props;
    const can = (permission: string) => auth.permissions.includes(permission);
    const { selected, toggle, clear } = useSelection();
    const list = useListVisit('/setting/settings', query, settings.per_page, clear);

    return (
        <Card>
            <CardHeader className="flex flex-row items-start justify-between gap-4">
                <div className="flex flex-col gap-1.5">
                    <CardTitle>App settings</CardTitle>
                    <CardDescription>Key and value pairs the application reads at runtime.</CardDescription>
                </div>
                {can('setting.create') && (
                    <Link href="/setting/settings/create" className={buttonVariants({ size: 'sm' })}>
                        <PlusIcon />
                        New setting
                    </Link>
                )}
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
                <div className="flex flex-wrap items-center gap-2">
                    <SearchForm
                        value={query.filter?.search ?? ''}
                        placeholder="Search keys and values"
                        onSearch={(search) => list({ filter: { search } })}
                    />
                    <ChoiceSelect
                        label="Status"
                        value={query.filter?.trashed ?? ''}
                        choices={trashedChoices}
                        onChange={(trashed) => list({ filter: { trashed } })}
                    />
                    {can('setting.delete') && selected.length > 0 && (
                        <Button
                            variant="destructive"
                            size="sm"
                            onClick={() =>
                                confirmThen(`Delete ${selected.length} settings?`, () =>
                                    router.post(
                                        '/setting/settings/bulk-delete',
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
                            {can('setting.delete') && <TableHead className="w-8" />}
                            <TableHead className="w-12">No</TableHead>
                            <TableHead>
                                <SortButton
                                    column="key"
                                    label="Key"
                                    sort={query.sort}
                                    onSort={(sort) => list({ sort })}
                                />
                            </TableHead>
                            <TableHead>
                                <SortButton
                                    column="value"
                                    label="Value"
                                    sort={query.sort}
                                    onSort={(sort) => list({ sort })}
                                />
                            </TableHead>
                            <TableHead />
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {settings.items.length === 0 && (
                            <TableRow>
                                <TableCell colSpan={5} className="text-center text-muted-foreground">
                                    No settings found.
                                </TableCell>
                            </TableRow>
                        )}
                        {settings.items.map((setting) => (
                            <TableRow key={setting.id}>
                                {can('setting.delete') && (
                                    <TableCell>
                                        {setting.deleted_at === null && (
                                            <Checkbox
                                                aria-label={`Select ${setting.key}`}
                                                checked={selected.includes(setting.id)}
                                                onCheckedChange={(checked) => toggle(setting.id, checked)}
                                            />
                                        )}
                                    </TableCell>
                                )}
                                <TableCell>{setting.order_no}</TableCell>
                                <TableCell className="font-mono text-sm">
                                    {setting.key}
                                    {setting.deleted_at !== null && (
                                        <Badge variant="secondary" className="ml-2 font-sans">
                                            Deleted
                                        </Badge>
                                    )}
                                </TableCell>
                                <TableCell className="max-w-80 truncate">{setting.value ?? '—'}</TableCell>
                                <TableCell className="text-right">
                                    {setting.deleted_at === null ? (
                                        <>
                                            {can('setting.update') && (
                                                <Link
                                                    href={`/setting/settings/${setting.id}/edit`}
                                                    className={buttonVariants({ variant: 'ghost', size: 'sm' })}
                                                >
                                                    Edit
                                                </Link>
                                            )}
                                            {can('setting.delete') && (
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    onClick={() =>
                                                        confirmThen(`Delete the ${setting.key} setting?`, () =>
                                                            router.delete(`/setting/settings/${setting.id}`, {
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
                                        can('setting.delete') && (
                                            <Button
                                                variant="ghost"
                                                size="sm"
                                                onClick={() =>
                                                    router.post(
                                                        `/setting/settings/${setting.id}/restore`,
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

                <Pager page={settings} onPage={(page) => list({ page })} />
            </CardContent>
        </Card>
    );
}

Index.layout = [AppLayout, { title: 'App settings', breadcrumbs: [{ title: 'Setting' }] }];
