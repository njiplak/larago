import { router } from '@inertiajs/react';
import { ArrowDownIcon, ArrowUpIcon } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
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

export function useSelection() {
    const [selected, setSelected] = useState<number[]>([]);

    const toggle = (id: number, checked: boolean) =>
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
