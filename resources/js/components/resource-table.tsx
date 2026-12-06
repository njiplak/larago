import { createColumnHelper, tableFeatures, useTable } from '@tanstack/react-table';
import type { ReactNode } from 'react';

import { SortButton } from '@/components/resource-list';
import { Checkbox } from '@/components/ui/checkbox';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

type Key = number | string;

export interface Column<T> {
    id: string;
    header: string;
    /** The column the server sorts by; setting it turns the header into a sort toggle. */
    sort?: string;
    cell: (row: T) => ReactNode;
    className?: string;
}

export interface RowSelection<T extends { id: Key }> {
    selected: T['id'][];
    toggle: (id: T['id'], checked: boolean) => void;
    label: (row: T) => string;
    /** Leaves a row out of bulk actions, such as a deleted row or the signed-in user. */
    canSelect?: (row: T) => boolean;
}

interface Props<T extends { id: Key; order_no?: number }> {
    rows: T[];
    columns: Column<T>[];
    sort: string;
    onSort: (sort: string) => void;
    empty: string;
    selection?: RowSelection<T>;
    actions?: (row: T) => ReactNode;
    /** Shows the row's number across pages, from the order_no the list envelope adds. */
    numbered?: boolean;
}

const features = tableFeatures({});

/**
 * A list page's table. The server sorts, filters, and pages, so the table only lays out the rows of the
 * current page; a header with a sort column reloads the list sorted by it.
 */
export function ResourceTable<T extends { id: Key; order_no?: number }>({
    rows,
    columns,
    sort,
    onSort,
    empty,
    selection,
    actions,
    numbered = true,
}: Props<T>) {
    const shown = [
        ...(selection ? [selectionColumn(selection)] : []),
        ...(numbered ? [{ id: 'order_no', header: 'No', className: 'w-12', cell: (row: T) => row.order_no }] : []),
        ...columns,
        ...(actions ? [{ id: 'actions', header: '', className: 'text-right', cell: actions }] : []),
    ];
    const byID = new Map(shown.map((column) => [column.id, column]));

    const helper = createColumnHelper<typeof features, T>();
    const table = useTable({
        features,
        data: rows,
        getRowId: (row) => String(row.id),
        columns: shown.map((column) =>
            helper.display({
                id: column.id,
                header: () =>
                    column.sort ? (
                        <SortButton column={column.sort} label={column.header} sort={sort} onSort={onSort} />
                    ) : (
                        column.header
                    ),
                cell: ({ row }) => column.cell(row.original),
            }),
        ),
    });

    return (
        <Table>
            <TableHeader>
                {table.getHeaderGroups().map((group) => (
                    <TableRow key={group.id}>
                        {group.headers.map((header) => (
                            <TableHead key={header.id} className={byID.get(header.column.id)?.className}>
                                <table.FlexRender header={header} />
                            </TableHead>
                        ))}
                    </TableRow>
                ))}
            </TableHeader>
            <TableBody>
                {rows.length === 0 && (
                    <TableRow>
                        <TableCell colSpan={shown.length} className="text-center text-muted-foreground">
                            {empty}
                        </TableCell>
                    </TableRow>
                )}
                {table.getRowModel().rows.map((row) => (
                    <TableRow key={row.id}>
                        {row.getAllCells().map((cell) => (
                            <TableCell key={cell.id} className={byID.get(cell.column.id)?.className}>
                                <table.FlexRender cell={cell} />
                            </TableCell>
                        ))}
                    </TableRow>
                ))}
            </TableBody>
        </Table>
    );
}

function selectionColumn<T extends { id: Key }>(selection: RowSelection<T>): Column<T> {
    return {
        id: 'select',
        header: '',
        className: 'w-8',
        cell: (row) =>
            (selection.canSelect?.(row) ?? true) && (
                <Checkbox
                    aria-label={selection.label(row)}
                    checked={selection.selected.includes(row.id)}
                    onCheckedChange={(checked) => selection.toggle(row.id, checked)}
                />
            ),
    };
}
