import { router } from '@inertiajs/react';

import { ChoiceSelect, Pager, ResourceCard, Toolbar, useListVisit } from '@/components/resource-list';
import { ResourceTable } from '@/components/resource-table';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import AppLayout from '@/layouts/AppLayout';
import type { AppNotification, ListQuery, Paginated } from '@/types';

interface Props {
    notifications: Paginated<AppNotification>;
    query: ListQuery;
}

const readChoices = [
    { value: '', label: 'All notifications' },
    { value: '1', label: 'Unread only' },
];

export default function Index({ notifications, query }: Props) {
    const list = useListVisit('/notifications', query, notifications.per_page);

    return (
        <ResourceCard
            title="Notifications"
            description="Messages from the app, newest first."
            actions={
                <Button
                    variant="outline"
                    size="sm"
                    onClick={() => router.post('/notifications/read-all', {}, { preserveScroll: true })}
                >
                    Mark all as read
                </Button>
            }
        >
            <Toolbar>
                <ChoiceSelect
                    label="Show"
                    value={query.filter?.unread ?? ''}
                    choices={readChoices}
                    onChange={(unread) => list({ filter: { unread } })}
                />
            </Toolbar>

            <ResourceTable
                rows={notifications.items}
                sort={query.sort}
                onSort={(sort) => list({ sort })}
                empty="No notifications yet."
                numbered={false}
                columns={[
                    {
                        id: 'title',
                        header: 'Notification',
                        cell: (notification) => (
                            <div className="flex flex-col gap-0.5">
                                <span className={notification.read_at === null ? 'font-medium' : undefined}>
                                    {notification.title}
                                    {notification.read_at === null && <Badge className="ml-2">New</Badge>}
                                </span>
                                {notification.body && (
                                    <span className="text-sm text-muted-foreground">{notification.body}</span>
                                )}
                            </div>
                        ),
                    },
                    {
                        id: 'created_at',
                        header: 'Received',
                        sort: 'created_at',
                        className: 'whitespace-nowrap',
                        cell: (notification) => new Date(notification.created_at).toLocaleString(),
                    },
                ]}
                actions={(notification) =>
                    (notification.url !== null || notification.read_at === null) && (
                        <Button
                            variant="ghost"
                            size="sm"
                            onClick={() =>
                                router.patch(`/notifications/${notification.id}`, {}, { preserveScroll: true })
                            }
                        >
                            {notification.url !== null ? 'Open' : 'Mark as read'}
                        </Button>
                    )
                }
            />

            <Pager page={notifications} onPage={(page) => list({ page })} />
        </ResourceCard>
    );
}

Index.layout = [AppLayout, { title: 'Notifications' }];
