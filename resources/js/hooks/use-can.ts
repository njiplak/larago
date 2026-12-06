import { usePage } from '@inertiajs/react';

/** Returns a check for the signed-in user's permissions, such as can('role.create'). */
export function useCan() {
    const { permissions } = usePage().props.auth;

    return (permission: string) => permissions.includes(permission);
}
