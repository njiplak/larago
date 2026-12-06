import {
    BulkDeleteButton,
    DeleteButton,
    EditLink,
    ExportLink,
    Pager,
    ResourceCard,
    RestoreButton,
    SearchForm,
    Toolbar,
    TrashedSelect,
    useListVisit,
    useSelection,
} from '@/components/resource-list';
import { ResourceTable } from '@/components/resource-table';
import { Badge } from '@/components/ui/badge';
import { useCan } from '@/hooks/use-can';
import AppLayout from '@/layouts/AppLayout';
import type { ListQuery, Paginated, Setting } from '@/types';

interface Props {
    settings: Paginated<Setting>;
    query: ListQuery;
}

export default function Index({ settings, query }: Props) {
    const can = useCan();
    const selection = useSelection();
    const list = useListVisit('/setting/settings', query, settings.per_page, selection.clear);

    return (
        <ResourceCard
            title="App settings"
            description="Key and value pairs the application reads at runtime."
            create={can('setting.create') && { href: '/setting/settings/create', label: 'New setting' }}
            actions={<ExportLink url="/setting/settings/export" query={query} />}
        >
            <Toolbar>
                <SearchForm
                    value={query.filter?.search ?? ''}
                    placeholder="Search keys and values"
                    onSearch={(search) => list({ filter: { search } })}
                />
                <TrashedSelect
                    noun="settings"
                    value={query.filter?.trashed ?? ''}
                    onChange={(trashed) => list({ filter: { trashed } })}
                />
                {can('setting.delete') && (
                    <BulkDeleteButton
                        url="/setting/settings/bulk-delete"
                        noun="settings"
                        selected={selection.selected}
                        onDeleted={selection.clear}
                    />
                )}
            </Toolbar>

            <ResourceTable
                rows={settings.items}
                sort={query.sort}
                onSort={(sort) => list({ sort })}
                empty="No settings found."
                selection={
                    can('setting.delete')
                        ? {
                              ...selection,
                              label: (setting) => `Select ${setting.key}`,
                              canSelect: (setting) => setting.deleted_at === null,
                          }
                        : undefined
                }
                columns={[
                    {
                        id: 'key',
                        header: 'Key',
                        sort: 'key',
                        className: 'font-mono text-sm',
                        cell: (setting) => (
                            <>
                                {setting.key}
                                {setting.deleted_at !== null && (
                                    <Badge variant="secondary" className="ml-2 font-sans">
                                        Deleted
                                    </Badge>
                                )}
                            </>
                        ),
                    },
                    {
                        id: 'type',
                        header: 'Type',
                        sort: 'type',
                        cell: (setting) => <Badge variant="outline">{setting.type}</Badge>,
                    },
                    {
                        id: 'value',
                        header: 'Value',
                        sort: 'value',
                        className: 'max-w-80 truncate',
                        cell: (setting) => setting.value ?? '—',
                    },
                    {
                        id: 'public',
                        header: 'Public',
                        sort: 'public',
                        cell: (setting) => (setting.public ? 'Yes' : '—'),
                    },
                ]}
                actions={(setting) =>
                    setting.deleted_at === null ? (
                        <>
                            {can('setting.update') && <EditLink href={`/setting/settings/${setting.id}/edit`} />}
                            {can('setting.delete') && (
                                <DeleteButton
                                    url={`/setting/settings/${setting.id}`}
                                    confirm={`Delete the ${setting.key} setting?`}
                                />
                            )}
                        </>
                    ) : (
                        can('setting.delete') && <RestoreButton url={`/setting/settings/${setting.id}/restore`} />
                    )
                }
            />

            <Pager page={settings} onPage={(page) => list({ page })} />
        </ResourceCard>
    );
}

Index.layout = [AppLayout, { title: 'App settings', breadcrumbs: [{ title: 'Setting' }] }];
