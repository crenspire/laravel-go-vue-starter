<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';
import { Activity as ActivityIcon, KeyRound, ShieldCheck, Users } from '@lucide/vue';
import ActivityList from '@/components/ActivityList.vue';
import AdminPage from '@/components/AdminPage.vue';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { getInitials } from '@/composables/useInitials';
import { usePermissions } from '@/composables/usePermissions';
import { timeAgo } from '@/lib/format';
import * as admin from '@/routes/admin';
import type { Activity, AdminUser } from '@/types';

defineOptions({
    layout: { breadcrumbs: [{ title: 'Administration', href: admin.dashboard() }] },
});

const props = defineProps<{
    counts: { users: number; roles: number; permissions: number; activities: number };
    recentUsers: AdminUser[];
    recentActivity: Activity[];
}>();

const { can } = usePermissions();
const stats = [
    { label: 'Users', value: props.counts.users, icon: Users, href: admin.users.index(), permission: 'users.view' },
    {
        label: 'Roles',
        value: props.counts.roles,
        icon: ShieldCheck,
        href: admin.roles.index(),
        permission: 'roles.manage',
    },
    {
        label: 'Permissions',
        value: props.counts.permissions,
        icon: KeyRound,
        href: admin.permissions.index(),
        permission: 'roles.manage',
    },
    {
        label: 'Activities',
        value: props.counts.activities,
        icon: ActivityIcon,
        href: admin.activity.index(),
        permission: 'activity.view',
    },
];
</script>

<template>
    <Head title="Administration" />
    <AdminPage title="Administration" description="An overview of your application.">
        <template v-if="can('insight.view')" #actions>
            <Button variant="outline" as-child>
                <a :href="admin.insight.url()">Open Insight</a>
            </Button>
        </template>

        <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <Card v-for="stat in stats" :key="stat.label">
                <CardHeader>
                    <CardDescription class="flex items-center gap-2">
                        <component :is="stat.icon" class="size-4" /> {{ stat.label }}
                    </CardDescription>
                    <CardTitle class="text-3xl">
                        <Link v-if="can(stat.permission)" :href="stat.href">{{ stat.value }}</Link>
                        <template v-else>{{ stat.value }}</template>
                    </CardTitle>
                </CardHeader>
            </Card>
        </div>

        <div class="grid gap-4 lg:grid-cols-2">
            <Card>
                <CardHeader>
                    <CardTitle>New users</CardTitle>
                    <CardDescription>The latest sign-ups.</CardDescription>
                </CardHeader>
                <CardContent>
                    <ul class="divide-y">
                        <li v-for="user in recentUsers" :key="user.id" class="flex items-center gap-3 py-3">
                            <Avatar class="size-8">
                                <AvatarImage v-if="user.avatar" :src="user.avatar" :alt="user.name" />
                                <AvatarFallback>{{ getInitials(user.name) }}</AvatarFallback>
                            </Avatar>
                            <div class="min-w-0 flex-1">
                                <p class="truncate text-sm font-medium">{{ user.name }}</p>
                                <p class="truncate text-xs text-muted-foreground">{{ user.email }}</p>
                            </div>
                            <div class="flex gap-1">
                                <Badge v-for="role in user.roles" :key="role" variant="secondary">{{ role }}</Badge>
                            </div>
                            <span class="text-xs text-muted-foreground">{{ timeAgo(user.created_at) }}</span>
                        </li>
                    </ul>
                </CardContent>
            </Card>
            <Card>
                <CardHeader>
                    <CardTitle>Recent activity</CardTitle>
                    <CardDescription>What's been happening across the application.</CardDescription>
                </CardHeader>
                <CardContent>
                    <ActivityList :activities="recentActivity" />
                </CardContent>
            </Card>
        </div>
    </AdminPage>
</template>
