import { usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

/** The logged-in user's roles and permissions, as the server shares them. */
export function usePermissions() {
    const page = usePage();
    const permissions = computed(() => page.props.auth?.permissions ?? []);
    const roles = computed(() => page.props.auth?.roles ?? []);

    return {
        roles,
        permissions,
        can: (permission: string) => permissions.value.includes(permission),
        canAny: (...list: string[]) => list.some((permission) => permissions.value.includes(permission)),
        hasRole: (role: string) => roles.value.includes(role),
    };
}
