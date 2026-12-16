<script setup lang="ts">
import { Head, Link, router } from '@inertiajs/vue3';
import { MoreHorizontal, Plus, Search } from '@lucide/vue';
import { ref } from 'vue';
import AdminPage from '@/components/AdminPage.vue';
import Pagination from '@/components/Pagination.vue';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { getInitials } from '@/composables/useInitials';
import { usePermissions } from '@/composables/usePermissions';
import { ask, timeAgo } from '@/lib/format';
import * as admin from '@/routes/admin';
import type { AdminUser, Paginated } from '@/types';

defineOptions({
    layout: {
        breadcrumbs: [
            { title: 'Administration', href: admin.dashboard() },
            { title: 'Users', href: admin.users.index() },
        ],
    },
});

type Filters = { search: string | null; role: string | null };

const props = defineProps<{
    users: Paginated<AdminUser>;
    roles: string[];
    filters: Filters;
}>();

const { can } = usePermissions();
const search = ref(props.filters.search ?? '');

function apply(next: Partial<Filters>) {
    router.get(
        admin.users.index.url(),
        { search: search.value || undefined, role: props.filters.role || undefined, ...next },
        { preserveState: true, preserveScroll: true, replace: true },
    );
}

function setRole(value: unknown) {
    apply({ role: value === 'all' ? null : String(value) });
}
</script>

<template>
    <Head title="Users" />
    <AdminPage title="Users" description="Everyone who has an account.">
        <template v-if="can('users.create')" #actions>
            <Button as-child>
                <Link :href="admin.users.create()"><Plus /> New user</Link>
            </Button>
        </template>

        <div class="flex flex-wrap items-center gap-2">
            <form class="relative w-full max-w-sm" @submit.prevent="apply({ search: search || null })">
                <Search class="absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
                <Input v-model="search" placeholder="Search by name or email" class="pl-8" />
            </form>
            <Select :model-value="filters.role ?? 'all'" @update:model-value="setRole">
                <SelectTrigger class="w-44">
                    <SelectValue placeholder="All roles" />
                </SelectTrigger>
                <SelectContent>
                    <SelectItem value="all">All roles</SelectItem>
                    <SelectItem v-for="role in roles" :key="role" :value="role">{{ role }}</SelectItem>
                </SelectContent>
            </Select>
        </div>

        <div class="rounded-lg border">
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>User</TableHead>
                        <TableHead>Roles</TableHead>
                        <TableHead>Status</TableHead>
                        <TableHead>Joined</TableHead>
                        <TableHead class="w-10" />
                    </TableRow>
                </TableHeader>
                <TableBody>
                    <TableRow v-if="users.data.length === 0">
                        <TableCell :colspan="5" class="py-10 text-center text-muted-foreground"
                            >No users match.</TableCell
                        >
                    </TableRow>
                    <TableRow v-for="user in users.data" :key="user.id">
                        <TableCell>
                            <div class="flex items-center gap-3">
                                <Avatar class="size-8">
                                    <AvatarImage v-if="user.avatar" :src="user.avatar" :alt="user.name" />
                                    <AvatarFallback>{{ getInitials(user.name) }}</AvatarFallback>
                                </Avatar>
                                <div>
                                    <p class="font-medium">{{ user.name }}</p>
                                    <p class="text-xs text-muted-foreground">{{ user.email }}</p>
                                </div>
                            </div>
                        </TableCell>
                        <TableCell>
                            <div class="flex flex-wrap gap-1">
                                <span v-if="user.roles.length === 0" class="text-muted-foreground">—</span>
                                <Badge
                                    v-for="role in user.roles"
                                    :key="role"
                                    :variant="role === 'super-admin' ? 'default' : 'secondary'"
                                >
                                    {{ role }}
                                </Badge>
                            </div>
                        </TableCell>
                        <TableCell>
                            <Badge v-if="user.email_verified_at" variant="outline">Verified</Badge>
                            <Badge v-else variant="outline" class="text-amber-600">Unverified</Badge>
                        </TableCell>
                        <TableCell class="text-muted-foreground">{{ timeAgo(user.created_at) }}</TableCell>
                        <TableCell>
                            <DropdownMenu>
                                <DropdownMenuTrigger as-child>
                                    <Button variant="ghost" size="icon" :aria-label="`Actions for ${user.name}`">
                                        <MoreHorizontal />
                                    </Button>
                                </DropdownMenuTrigger>
                                <DropdownMenuContent align="end">
                                    <DropdownMenuItem v-if="can('users.update')" as-child>
                                        <Link :href="admin.users.edit(user.id)">Edit</Link>
                                    </DropdownMenuItem>
                                    <DropdownMenuItem v-if="can('users.impersonate')" as-child>
                                        <Link :href="admin.users.impersonate(user.id)" as="button" class="w-full">
                                            Impersonate
                                        </Link>
                                    </DropdownMenuItem>
                                    <template v-if="can('users.delete')">
                                        <DropdownMenuSeparator />
                                        <DropdownMenuItem as-child variant="destructive">
                                            <Link
                                                :href="admin.users.destroy(user.id)"
                                                as="button"
                                                class="w-full"
                                                preserve-scroll
                                                :on-before="() => ask(`Delete ${user.name}? This can't be undone.`)"
                                            >
                                                Delete
                                            </Link>
                                        </DropdownMenuItem>
                                    </template>
                                </DropdownMenuContent>
                            </DropdownMenu>
                        </TableCell>
                    </TableRow>
                </TableBody>
            </Table>
        </div>

        <Pagination :page="users" :query="{ search: filters.search, role: filters.role }" />
    </AdminPage>
</template>
