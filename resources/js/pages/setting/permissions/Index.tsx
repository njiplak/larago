import {
    BulkDeleteButton,
    DeleteButton,
    EditLink,
    ExportLink,
    Pager,
    ResourceCard,
    SearchForm,
    Toolbar,
    useListVisit,
    useSelection,
} from '@/components/resource-list';
import { ResourceTable } from '@/components/resource-table';
import { Badge } from '@/components/ui/badge';
import { useCan } from '@/hooks/use-can';
import AppLayout from '@/layouts/AppLayout';
import type { ListQuery, Paginated, Permission } from '@/types';

interface Props {
    permissions: Paginated<Permission>;
    query: ListQuery;
    guarded: string[];
}

export default function Index({ permissions, query, guarded }: Props) {
    const can = useCan();
    const selection = useSelection();
    const list = useListVisit('/setting/permissions', query, permissions.per_page, selection.clear);
    const isGuard = (permission: Permission) => guarded.includes(permission.name);

    return (
        <ResourceCard
            title="Permissions"
            description="Permissions are named module.action. Those marked as route guards come from the seeder."
            create={can('permission.create') && { href: '/setting/permissions/create', label: 'New permission' }}
            actions={<ExportLink url="/setting/permissions/export" query={query} />}
        >
            <Toolbar>
                <SearchForm
                    value={query.filter?.search ?? ''}
                    placeholder="Search permissions"
                    onSearch={(search) => list({ filter: { search } })}
                />
                {can('permission.delete') && (
                    <BulkDeleteButton
                        url="/setting/permissions/bulk-delete"
                        noun="permissions"
                        selected={selection.selected}
                        onDeleted={selection.clear}
                    />
                )}
            </Toolbar>

            <ResourceTable
                rows={permissions.items}
                sort={query.sort}
                onSort={(sort) => list({ sort })}
                empty="No permissions found."
                selection={
                    can('permission.delete')
                        ? {
                              ...selection,
                              label: (permission) => `Select ${permission.name}`,
                              canSelect: (permission) => !isGuard(permission),
                          }
                        : undefined
                }
                columns={[
                    {
                        id: 'name',
                        header: 'Name',
                        sort: 'name',
                        className: 'font-medium',
                        cell: (permission) => (
                            <>
                                {permission.name}
                                {isGuard(permission) && (
                                    <Badge variant="secondary" className="ml-2">
                                        Route guard
                                    </Badge>
                                )}
                            </>
                        ),
                    },
                ]}
                actions={(permission) =>
                    !isGuard(permission) && (
                        <>
                            {can('permission.update') && (
                                <EditLink href={`/setting/permissions/${permission.id}/edit`} />
                            )}
                            {can('permission.delete') && (
                                <DeleteButton
                                    url={`/setting/permissions/${permission.id}`}
                                    confirm={`Delete the ${permission.name} permission?`}
                                />
                            )}
                        </>
                    )
                }
            />

            <Pager page={permissions} onPage={(page) => list({ page })} />
        </ResourceCard>
    );
}

Index.layout = [AppLayout, { title: 'Permissions', breadcrumbs: [{ title: 'Setting' }] }];
