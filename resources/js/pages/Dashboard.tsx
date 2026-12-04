import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import AppLayout from '@/layouts/AppLayout';

const stats = [
    { title: 'Projects', value: '—' },
    { title: 'Open tasks', value: '—' },
    { title: 'Team members', value: '—' },
];

export default function Dashboard() {
    return (
        <>
            <div className="grid gap-4 md:grid-cols-3">
                {stats.map((stat) => (
                    <Card key={stat.title}>
                        <CardHeader>
                            <CardDescription>{stat.title}</CardDescription>
                            <CardTitle className="text-3xl tabular-nums">{stat.value}</CardTitle>
                        </CardHeader>
                    </Card>
                ))}
            </div>
            <Card className="flex-1">
                <CardHeader>
                    <CardTitle>Recent activity</CardTitle>
                    <CardDescription>Placeholder content until the dashboard has real data.</CardDescription>
                </CardHeader>
                <CardContent className="flex flex-col gap-3">
                    {Array.from({ length: 5 }, (_, index) => (
                        <Skeleton key={index} className="h-10 w-full" />
                    ))}
                </CardContent>
            </Card>
        </>
    );
}

Dashboard.layout = [AppLayout, { breadcrumbs: [{ title: 'Dashboard', href: '/dashboard' }] }];
