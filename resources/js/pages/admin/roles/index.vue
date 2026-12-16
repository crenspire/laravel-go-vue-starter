<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';
import { Plus } from '@lucide/vue';
import AdminPage from '@/components/AdminPage.vue';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { ask } from '@/lib/format';
import * as admin from '@/routes/admin';
import type { Role } from '@/types';

defineOptions({
    layout: {
        breadcrumbs: [
            { title: 'Administration', href: admin.dashboard() },
            { title: 'Roles', href: admin.roles.index() },
        ],
    },
});

defineProps<{ roles: Role[] }>();
</script>

<template>
    <Head title="Roles" />
    <AdminPage
        title="Roles"
        description="Groups of permissions you give to users. The super-admin role passes every check."
    >
        <template #actions>
            <Button as-child>
                <Link :href="admin.roles.create()"><Plus /> New role</Link>
            </Button>
        </template>

        <div class="rounded-lg border">
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Role</TableHead>
                        <TableHead>Permissions</TableHead>
                        <TableHead class="text-right">Users</TableHead>
                        <TableHead class="w-32" />
                    </TableRow>
                </TableHeader>
                <TableBody>
                    <TableRow v-for="role in roles" :key="role.id">
                        <TableCell class="font-medium">{{ role.name }}</TableCell>
                        <TableCell class="whitespace-normal">
                            <div class="flex flex-wrap gap-1">
                                <Badge v-if="role.name === 'super-admin'">every permission</Badge>
                                <span v-else-if="role.permissions.length === 0" class="text-muted-foreground">—</span>
                                <template v-else>
                                    <Badge v-for="permission in role.permissions" :key="permission" variant="secondary">
                                        {{ permission }}
                                    </Badge>
                                </template>
                            </div>
                        </TableCell>
                        <TableCell class="text-right">{{ role.users_count }}</TableCell>
                        <TableCell class="text-right">
                            <div class="flex justify-end gap-1">
                                <Button variant="ghost" size="sm" as-child>
                                    <Link :href="admin.roles.edit(role.id)">Edit</Link>
                                </Button>
                                <Button
                                    v-if="role.name !== 'super-admin'"
                                    variant="ghost"
                                    size="sm"
                                    class="text-destructive"
                                    as-child
                                >
                                    <Link
                                        :href="admin.roles.destroy(role.id)"
                                        as="button"
                                        preserve-scroll
                                        :on-before="() => ask(`Delete the ${role.name} role?`)"
                                    >
                                        Delete
                                    </Link>
                                </Button>
                            </div>
                        </TableCell>
                    </TableRow>
                </TableBody>
            </Table>
        </div>
    </AdminPage>
</template>
