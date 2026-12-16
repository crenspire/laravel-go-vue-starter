<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import {
    Activity,
    BookOpen,
    DatabaseBackup,
    FolderGit2,
    Gauge,
    KeyRound,
    LayoutGrid,
    Settings2,
    ShieldCheck,
    Users,
} from '@lucide/vue';
import { computed } from 'vue';
import AppLogo from '@/components/AppLogo.vue';
import NavFooter from '@/components/NavFooter.vue';
import NavMain from '@/components/NavMain.vue';
import NavUser from '@/components/NavUser.vue';
import {
    Sidebar,
    SidebarContent,
    SidebarFooter,
    SidebarHeader,
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
} from '@/components/ui/sidebar';
import { usePermissions } from '@/composables/usePermissions';
import { dashboard } from '@/routes';
import * as admin from '@/routes/admin';
import type { NavItem } from '@/types';

const mainNavItems: NavItem[] = [
    {
        title: 'Dashboard',
        href: dashboard(),
        icon: LayoutGrid,
    },
];

const adminNavItems: (NavItem & { permission: string })[] = [
    { title: 'Overview', href: admin.dashboard(), icon: Gauge, permission: 'admin.access' },
    { title: 'Users', href: admin.users.index(), icon: Users, permission: 'users.view' },
    { title: 'Roles', href: admin.roles.index(), icon: ShieldCheck, permission: 'roles.manage' },
    { title: 'Permissions', href: admin.permissions.index(), icon: KeyRound, permission: 'roles.manage' },
    { title: 'Activity', href: admin.activity.index(), icon: Activity, permission: 'activity.view' },
    { title: 'Settings', href: admin.settings.edit(), icon: Settings2, permission: 'settings.manage' },
    { title: 'Backups', href: admin.backups.index(), icon: DatabaseBackup, permission: 'backups.manage' },
];

const footerNavItems: NavItem[] = [
    {
        title: 'Repository',
        href: 'https://github.com/crenspire',
        icon: FolderGit2,
    },
    {
        title: 'Documentation',
        href: 'https://github.com/crenspire',
        icon: BookOpen,
    },
];

const { can } = usePermissions();
const adminItems = computed(() => (can('admin.access') ? adminNavItems.filter((item) => can(item.permission)) : []));
</script>

<template>
    <Sidebar collapsible="icon" variant="inset">
        <SidebarHeader>
            <SidebarMenu>
                <SidebarMenuItem>
                    <SidebarMenuButton size="lg" as-child>
                        <Link :href="dashboard()">
                            <AppLogo />
                        </Link>
                    </SidebarMenuButton>
                </SidebarMenuItem>
            </SidebarMenu>
        </SidebarHeader>

        <SidebarContent>
            <NavMain :items="mainNavItems" />
            <NavMain v-if="adminItems.length > 0" :items="adminItems" label="Administration" />
        </SidebarContent>

        <SidebarFooter>
            <NavFooter :items="footerNavItems" />
            <NavUser />
        </SidebarFooter>
    </Sidebar>
    <slot />
</template>
