import { Link, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import AppLayout from '@/layouts/AppLayout';
import type { Activity } from '@/types';

interface Stat {
    title: string;
    value: number;
    href: string;
}

interface Props {
    stats: Stat[];
    /** Present only for users who may view the activity log. */
    activities?: Activity[];
}

export default function Dashboard({ stats, activities }: Props) {
    const { auth } = usePage().props;

    if (stats.length === 0 && activities === undefined) {
        return (
            <Card>
                <CardHeader>
                    <CardTitle>Welcome, {auth.user?.name}</CardTitle>
                    <CardDescription>
                        You're signed in. Ask an administrator for a role when you need access to more of the app.
                    </CardDescription>
                </CardHeader>
            </Card>
        );
    }

    return (
        <>
            {stats.length > 0 && (
                <div className="grid gap-4 md:grid-cols-3">
                    {stats.map((stat) => (
                        <Link key={stat.title} href={stat.href} className="rounded-xl">
                            <Card className="transition-colors hover:bg-muted/50">
                                <CardHeader>
                                    <CardDescription>{stat.title}</CardDescription>
                                    <CardTitle className="text-3xl tabular-nums">{stat.value}</CardTitle>
                                </CardHeader>
                            </Card>
                        </Link>
                    ))}
                </div>
            )}
            {activities !== undefined && (
                <Card className="flex-1">
                    <CardHeader>
                        <CardTitle>Recent activity</CardTitle>
                        <CardDescription>
                            The latest changes and sign-ins.{' '}
                            <Link href="/setting/activities" className="underline underline-offset-4">
                                See all activity
                            </Link>
                        </CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-col divide-y">
                        {activities.length === 0 && <p className="text-sm text-muted-foreground">No activity yet.</p>}
                        {activities.map((activity) => (
                            <div key={activity.id} className="flex items-center gap-3 py-2.5 text-sm">
                                <Badge variant="secondary">{activity.event}</Badge>
                                <span className="truncate">
                                    {activity.subject_type ? `${activity.subject_type} #${activity.subject_id}` : '—'}
                                    <span className="text-muted-foreground">
                                        {' '}
                                        by {activity.causer?.name ?? 'System'}
                                    </span>
                                </span>
                                <time
                                    dateTime={activity.created_at}
                                    className="ml-auto shrink-0 text-muted-foreground tabular-nums"
                                >
                                    {new Date(activity.created_at).toLocaleString()}
                                </time>
                            </div>
                        ))}
                    </CardContent>
                </Card>
            )}
        </>
    );
}

Dashboard.layout = [AppLayout, { breadcrumbs: [{ title: 'Dashboard', href: '/dashboard' }] }];
