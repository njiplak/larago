import { type RefObject, useEffect } from 'react';

/**
 * Focuses the referenced field when `key` is pressed, unless the user is already typing
 * somewhere or holding a modifier for a browser shortcut.
 */
export function useFocusShortcut(key: string, ref: RefObject<HTMLElement | null>) {
    useEffect(() => {
        function onKeyDown(event: KeyboardEvent) {
            const target = event.target as HTMLElement;
            const typing = target.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName);

            if (event.key.toLowerCase() !== key || typing || event.metaKey || event.ctrlKey || event.altKey) {
                return;
            }

            event.preventDefault();
            ref.current?.focus();
        }

        window.addEventListener('keydown', onKeyDown);

        return () => window.removeEventListener('keydown', onKeyDown);
    }, [key, ref]);
}
