import { usePage } from '@inertiajs/react';

/**
 * Returns a feature flag's value for the signed-in user, or the app-wide value: false when it's off, true
 * or its variant when it's on. Define flags in features/features.go.
 */
export function useFlag(name: string) {
    return usePage().props.flags[name] ?? false;
}
