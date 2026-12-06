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
import { useCan } from '@/hooks/use-can';
import AppLayout from '@/layouts/AppLayout';
import type { ListQuery, Paginated, Role } from '@/types';

interface Props {
    roles: Paginated<Role>;
    query: ListQuery;
}

export default function Index({ roles, query }: Props) {
    const can = useCan();
    const selection = useSelection();
    const list = useListVisit('/setting/roles', query, roles.per_page, selection.clear);

    return (
        <ResourceCard
            title="Roles"
            description="Group permissions into roles and assign them to users."
            create={can('role.create') && { href: '/setting/roles/create', label: 'New role' }}
            actions={<ExportLink url="/setting/roles/export" query={query} />}
        >
            <Toolbar>
                <SearchForm
                    value={query.filter?.search ?? ''}
                    placeholder="Search roles"
                    onSearch={(search) => list({ filter: { search } })}
                />
                {can('role.delete') && (
                    <BulkDeleteButton
                        url="/setting/roles/bulk-delete"
                        noun="roles"
                        selected={selection.selected}
                        onDeleted={selection.clear}
                    />
                )}
            </Toolbar>

            <ResourceTable
                rows={roles.items}
                sort={query.sort}
                onSort={(sort) => list({ sort })}
                empty="No roles found."
                selection={can('role.delete') ? { ...selection, label: (role) => `Select ${role.name}` } : undefined}
                columns={[
                    { id: 'name', header: 'Name', sort: 'name', className: 'font-medium', cell: (role) => role.name },
                    { id: 'permissions', header: 'Permissions', cell: (role) => role.permissions?.length ?? 0 },
                ]}
                actions={(role) => (
                    <>
                        {can('role.update') && <EditLink href={`/setting/roles/${role.id}/edit`} />}
                        {can('role.delete') && (
                            <DeleteButton url={`/setting/roles/${role.id}`} confirm={`Delete the ${role.name} role?`} />
                        )}
                    </>
                )}
            />

            <Pager page={roles} onPage={(page) => list({ page })} />
        </ResourceCard>
    );
}

Index.layout = [AppLayout, { title: 'Roles', breadcrumbs: [{ title: 'Setting' }] }];
