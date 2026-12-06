import {
    ChoiceSelect,
    ExportLink,
    Pager,
    ResourceCard,
    SearchForm,
    Toolbar,
    useListVisit,
} from '@/components/resource-list';
import { ResourceTable } from '@/components/resource-table';
import { Badge } from '@/components/ui/badge';
import AppLayout from '@/layouts/AppLayout';
import type { Activity, ListQuery, Paginated } from '@/types';

interface Props {
    activities: Paginated<Activity>;
    query: ListQuery;
}

const eventChoices = [
    { value: '', label: 'Any event' },
    { value: 'created', label: 'Created' },
    { value: 'updated', label: 'Updated' },
    { value: 'deleted', label: 'Deleted' },
    { value: 'restored', label: 'Restored' },
    { value: 'login', label: 'Logged in' },
    { value: 'logout', label: 'Logged out' },
    { value: 'login-failed', label: 'Failed login' },
    { value: 'two-factor-failed', label: 'Failed two-factor code' },
    { value: 'password-changed', label: 'Password changed' },
    { value: 'password-reset', label: 'Password reset' },
    { value: 'logout-other-devices', label: 'Logged out other devices' },
    { value: 'user-invited', label: 'Invitation sent' },
    { value: 'two-factor-enabled', label: 'Two-factor turned on' },
    { value: 'two-factor-disabled', label: 'Two-factor turned off' },
];

export default function Index({ activities, query }: Props) {
    const list = useListVisit('/setting/activities', query, activities.per_page);

    return (
        <ResourceCard
            title="Activity"
            description="Every change and sign-in made through the app, newest first. The log is read-only."
            actions={<ExportLink url="/setting/activities/export" query={query} />}
        >
            <Toolbar>
                <SearchForm
                    value={query.filter?.search ?? ''}
                    placeholder="Search activity"
                    onSearch={(search) => list({ filter: { search } })}
                />
                <ChoiceSelect
                    label="Event"
                    value={query.filter?.event ?? ''}
                    choices={eventChoices}
                    onChange={(event) => list({ filter: { event } })}
                />
            </Toolbar>

            <ResourceTable
                rows={activities.items}
                sort={query.sort}
                onSort={(sort) => list({ sort })}
                empty="No activity yet."
                numbered={false}
                columns={[
                    {
                        id: 'created_at',
                        header: 'When',
                        sort: 'created_at',
                        className: 'whitespace-nowrap',
                        cell: (activity) => new Date(activity.created_at).toLocaleString(),
                    },
                    {
                        id: 'event',
                        header: 'Event',
                        cell: (activity) => <Badge variant="secondary">{activity.event}</Badge>,
                    },
                    {
                        id: 'subject',
                        header: 'Subject',
                        cell: (activity) =>
                            activity.subject_type ? `${activity.subject_type} #${activity.subject_id}` : '—',
                    },
                    { id: 'causer', header: 'By', cell: (activity) => activity.causer?.name ?? 'System' },
                    {
                        id: 'details',
                        header: 'Details',
                        className: 'max-w-80 truncate',
                        cell: (activity) => <span className="text-muted-foreground">{details(activity)}</span>,
                    },
                ]}
            />

            <Pager page={activities} onPage={(page) => list({ page })} />
        </ResourceCard>
    );
}

/** The attributes a change touched, or for a sign-in event, the email tried and where it came from. */
function details(activity: Activity) {
    const properties = activity.properties ?? {};
    const changed = Object.keys(properties.attributes ?? {});
    if (changed.length > 0) {
        return changed.join(', ');
    }

    return [properties.email, properties.ip].filter(Boolean).join(' from ');
}

Index.layout = [AppLayout, { title: 'Activity', breadcrumbs: [{ title: 'Setting' }] }];
