import { Link, router } from '@inertiajs/react';
import { ArrowDownIcon, ArrowUpIcon, DownloadIcon, PlusIcon } from 'lucide-react';
import { type ReactNode, useState } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { ListQuery, Paginated } from '@/types';

interface ListChanges {
    filter?: Record<string, string>;
    sort?: string;
    page?: number;
}

/**
 * Returns a function that reloads a list page with some of its query changed, in the
 * spatie/laravel-query-builder URL shape that repositories.ListQuery reads.
 */
export function useListVisit(url: string, query: ListQuery, perPage: number, onSuccess?: () => void) {
    return (changes: ListChanges) =>
        router.get(
            url,
            {
                filter: { ...query.filter, ...changes.filter },
                sort: changes.sort ?? query.sort,
                page: changes.page ?? 1,
                per_page: perPage,
            },
            { preserveState: true, preserveScroll: true, onSuccess },
        );
}

export function useSelection<K extends number | string = number>() {
    const [selected, setSelected] = useState<K[]>([]);

    const toggle = (id: K, checked: boolean) =>
        setSelected((current) => (checked ? [...current, id] : current.filter((selectedID) => selectedID !== id)));

    return { selected, toggle, clear: () => setSelected([]) };
}

export function confirmThen(message: string, action: () => void) {
    if (window.confirm(message)) {
        action();
    }
}

export function SearchForm({
    value,
    placeholder,
    onSearch,
}: {
    value: string;
    placeholder: string;
    onSearch: (value: string) => void;
}) {
    const [search, setSearch] = useState(value);

    return (
        <form
            className="flex-1"
            onSubmit={(event) => {
                event.preventDefault();
                onSearch(search);
            }}
        >
            <Input
                type="search"
                placeholder={placeholder}
                value={search}
                onChange={(event) => setSearch(event.target.value)}
            />
        </form>
    );
}

export function SortButton({
    column,
    label,
    sort,
    onSort,
}: {
    column: string;
    label: string;
    sort: string;
    onSort: (sort: string) => void;
}) {
    return (
        <button
            type="button"
            className="inline-flex items-center gap-1"
            onClick={() => onSort(sort === column ? `-${column}` : column)}
        >
            {label}
            {sort === column && <ArrowUpIcon className="size-3.5" />}
            {sort === `-${column}` && <ArrowDownIcon className="size-3.5" />}
        </button>
    );
}

export interface Choice {
    value: string;
    label: string;
}

export function ChoiceSelect({
    value,
    choices,
    onChange,
    label,
}: {
    value: string;
    choices: Choice[];
    onChange: (value: string) => void;
    label: string;
}) {
    return (
        <Select items={choices} value={value} onValueChange={(next) => onChange(next ?? '')}>
            <SelectTrigger aria-label={label} className="min-w-36">
                <SelectValue />
            </SelectTrigger>
            <SelectContent>
                {choices.map((choice) => (
                    <SelectItem key={choice.value} value={choice.value}>
                        {choice.label}
                    </SelectItem>
                ))}
            </SelectContent>
        </Select>
    );
}

export function Pager<T>({ page, onPage }: { page: Paginated<T>; onPage: (page: number) => void }) {
    return (
        <div className="flex items-center justify-between text-sm text-muted-foreground">
            <span>
                Page {page.current_page} of {page.total_page}
            </span>
            <div className="flex gap-2">
                <Button
                    variant="outline"
                    size="sm"
                    disabled={page.prev_page === null}
                    onClick={() => page.prev_page && onPage(page.prev_page)}
                >
                    Previous
                </Button>
                <Button
                    variant="outline"
                    size="sm"
                    disabled={page.next_page === null}
                    onClick={() => page.next_page && onPage(page.next_page)}
                >
                    Next
                </Button>
            </div>
        </div>
    );
}

/** The card a list page sits in, with its title and, for users who may create, a "New" button. */
export function ResourceCard({
    title,
    description,
    create,
    actions,
    children,
}: {
    title: string;
    description: string;
    create?: { href: string; label: string } | false;
    /** More buttons beside the "New" button, such as an export link. */
    actions?: ReactNode;
    children: ReactNode;
}) {
    return (
        <Card>
            <CardHeader className="flex flex-row items-start justify-between gap-4">
                <div className="flex flex-col gap-1.5">
                    <CardTitle>{title}</CardTitle>
                    <CardDescription>{description}</CardDescription>
                </div>
                <div className="flex shrink-0 items-center gap-2">
                    {actions}
                    {create && (
                        <Link href={create.href} className={buttonVariants({ size: 'sm' })}>
                            <PlusIcon />
                            {create.label}
                        </Link>
                    )}
                </div>
            </CardHeader>
            <CardContent className="flex flex-col gap-4">{children}</CardContent>
        </Card>
    );
}

/**
 * Downloads the list as a CSV with the same filters and sort the page shows. It's a plain link, not an
 * Inertia visit, so the browser saves the file.
 */
export function ExportLink({ url, query }: { url: string; query: ListQuery }) {
    const params = new URLSearchParams();
    for (const [name, value] of Object.entries(query.filter ?? {})) {
        if (value) {
            params.set(`filter[${name}]`, value);
        }
    }
    if (query.sort) {
        params.set('sort', query.sort);
    }
    const search = params.toString();

    return (
        <a
            href={search ? `${url}?${search}` : url}
            download
            className={buttonVariants({ variant: 'outline', size: 'sm' })}
        >
            <DownloadIcon />
            Export CSV
        </a>
    );
}

export function Toolbar({ children }: { children: ReactNode }) {
    return <div className="flex flex-wrap items-center gap-2">{children}</div>;
}

/** The status filter of a list with soft deletes, read by the filter[trashed] the repositories accept. */
export function TrashedSelect({
    value,
    noun,
    onChange,
}: {
    value: string;
    noun: string;
    onChange: (value: string) => void;
}) {
    const choices = [
        { value: '', label: `Active ${noun}` },
        { value: 'with', label: 'Active and deleted' },
        { value: 'only', label: `Deleted ${noun}` },
    ];

    return <ChoiceSelect label="Status" value={value} choices={choices} onChange={onChange} />;
}

export function BulkDeleteButton<K extends number | string>({
    url,
    noun,
    selected,
    onDeleted,
}: {
    url: string;
    noun: string;
    selected: K[];
    onDeleted: () => void;
}) {
    if (selected.length === 0) {
        return null;
    }

    return (
        <Button
            variant="destructive"
            size="sm"
            onClick={() =>
                confirmThen(`Delete ${selected.length} ${noun}?`, () =>
                    router.post(url, { ids: selected }, { preserveScroll: true, onSuccess: onDeleted }),
                )
            }
        >
            Delete {selected.length} selected
        </Button>
    );
}

export function EditLink({ href }: { href: string }) {
    return (
        <Link href={href} className={buttonVariants({ variant: 'ghost', size: 'sm' })}>
            Edit
        </Link>
    );
}

export function DeleteButton({ url, confirm }: { url: string; confirm: string }) {
    return (
        <Button
            variant="ghost"
            size="sm"
            onClick={() => confirmThen(confirm, () => router.delete(url, { preserveScroll: true }))}
        >
            Delete
        </Button>
    );
}

export function RestoreButton({ url }: { url: string }) {
    return (
        <Button variant="ghost" size="sm" onClick={() => router.post(url, {}, { preserveScroll: true })}>
            Restore
        </Button>
    );
}
