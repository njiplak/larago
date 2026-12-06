import { Link, router, usePage } from '@inertiajs/react';
import { MailPlusIcon } from 'lucide-react';

import {
    BulkDeleteButton,
    ChoiceSelect,
    confirmThen,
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
import { Button, buttonVariants } from '@/components/ui/button';
import { useCan } from '@/hooks/use-can';
import AppLayout from '@/layouts/AppLayout';
import type { ListQuery, Paginated, Role, User } from '@/types';

interface Props {
    users: Paginated<User>;
    query: ListQuery;
    roles: Role[];
}

export default function Index({ users, query, roles }: Props) {
    const { auth, features } = usePage().props;
    const can = useCan();
    const selection = useSelection();
    const list = useListVisit('/setting/users', query, users.per_page, selection.clear);
    const isSelf = (user: User) => user.id === auth.user?.id;

    const roleChoices = [
        { value: '', label: 'Any role' },
        ...roles.map((role) => ({ value: role.name, label: role.name })),
    ];

    return (
        <ResourceCard
            title="Users"
            description="Manage who can sign in and which role they hold."
            create={can('user.create') && { href: '/setting/users/create', label: 'New user' }}
            actions={
                <>
                    <ExportLink url="/setting/users/export" query={query} />
                    {features.registration === 'invite' && can('user.create') && (
                        <Link
                            href="/setting/users/invitations/create"
                            className={buttonVariants({ variant: 'outline', size: 'sm' })}
                        >
                            <MailPlusIcon />
                            Invite
                        </Link>
                    )}
                </>
            }
        >
            <Toolbar>
                <SearchForm
                    value={query.filter?.search ?? ''}
                    placeholder="Search by name or email"
                    onSearch={(search) => list({ filter: { search } })}
                />
                <ChoiceSelect
                    label="Role"
                    value={query.filter?.role ?? ''}
                    choices={roleChoices}
                    onChange={(role) => list({ filter: { role } })}
                />
                <TrashedSelect
                    noun="users"
                    value={query.filter?.trashed ?? ''}
                    onChange={(trashed) => list({ filter: { trashed } })}
                />
                {can('user.delete') && (
                    <BulkDeleteButton
                        url="/setting/users/bulk-delete"
                        noun="users"
                        selected={selection.selected}
                        onDeleted={selection.clear}
                    />
                )}
            </Toolbar>

            <ResourceTable
                rows={users.items}
                sort={query.sort}
                onSort={(sort) => list({ sort })}
                empty="No users found."
                selection={
                    can('user.delete')
                        ? {
                              ...selection,
                              label: (user) => `Select ${user.name}`,
                              canSelect: (user) => user.deleted_at === null && !isSelf(user),
                          }
                        : undefined
                }
                columns={[
                    {
                        id: 'name',
                        header: 'Name',
                        sort: 'name',
                        className: 'font-medium',
                        cell: (user) => (
                            <>
                                {user.name}
                                {user.deleted_at !== null && (
                                    <Badge variant="secondary" className="ml-2">
                                        Deleted
                                    </Badge>
                                )}
                            </>
                        ),
                    },
                    { id: 'email', header: 'Email', sort: 'email', cell: (user) => user.email },
                    {
                        id: 'role',
                        header: 'Role',
                        cell: (user) => user.roles?.map((role) => role.name).join(', ') || '—',
                    },
                ]}
                actions={(user) =>
                    user.deleted_at === null ? (
                        <>
                            {can('user.update') && <EditLink href={`/setting/users/${user.id}/edit`} />}
                            {features.twoFactor && can('user.update') && user.two_factor_confirmed_at !== null && (
                                <TwoFactorResetButton user={user} />
                            )}
                            {can('user.delete') && !isSelf(user) && (
                                <DeleteButton url={`/setting/users/${user.id}`} confirm={`Delete ${user.name}?`} />
                            )}
                        </>
                    ) : (
                        can('user.delete') && <RestoreButton url={`/setting/users/${user.id}/restore`} />
                    )
                }
            />

            <Pager page={users} onPage={(page) => list({ page })} />
        </ResourceCard>
    );
}

function TwoFactorResetButton({ user }: { user: User }) {
    return (
        <Button
            variant="ghost"
            size="sm"
            onClick={() =>
                confirmThen(
                    `Reset two-factor authentication for ${user.name}? They will sign in with their password alone until they enroll again.`,
                    () => router.post(`/setting/users/${user.id}/two-factor-reset`, {}, { preserveScroll: true }),
                )
            }
        >
            Reset 2FA
        </Button>
    );
}

Index.layout = [AppLayout, { title: 'Users', breadcrumbs: [{ title: 'Setting' }] }];
