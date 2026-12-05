import { ChoiceSelect, Pager, SearchForm, SortButton, useListVisit } from '@/components/resource-list';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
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
];

export default function Index({ activities, query }: Props) {
    const list = useListVisit('/setting/activities', query, activities.per_page);

    return (
        <Card>
            <CardHeader>
                <CardTitle>Activity</CardTitle>
                <CardDescription>
                    Every change made through the app, newest first. The log is read-only.
                </CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-4">
                <div className="flex flex-wrap items-center gap-2">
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
                </div>

                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>
                                <SortButton
                                    column="created_at"
                                    label="When"
                                    sort={query.sort}
                                    onSort={(sort) => list({ sort })}
                                />
                            </TableHead>
                            <TableHead>Event</TableHead>
                            <TableHead>Subject</TableHead>
                            <TableHead>By</TableHead>
                            <TableHead>Changed</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {activities.items.length === 0 && (
                            <TableRow>
                                <TableCell colSpan={5} className="text-center text-muted-foreground">
                                    No activity yet.
                                </TableCell>
                            </TableRow>
                        )}
                        {activities.items.map((activity) => (
                            <TableRow key={activity.id}>
                                <TableCell className="whitespace-nowrap">
                                    {new Date(activity.created_at).toLocaleString()}
                                </TableCell>
                                <TableCell>
                                    <Badge variant="secondary">{activity.event}</Badge>
                                </TableCell>
                                <TableCell>
                                    {activity.subject_type} #{activity.subject_id}
                                </TableCell>
                                <TableCell>{activity.causer?.name ?? 'System'}</TableCell>
                                <TableCell className="max-w-80 truncate text-muted-foreground">
                                    {Object.keys(activity.properties?.attributes ?? {}).join(', ')}
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>

                <Pager page={activities} onPage={(page) => list({ page })} />
            </CardContent>
        </Card>
    );
}

Index.layout = [AppLayout, { title: 'Activity', breadcrumbs: [{ title: 'Setting' }] }];
