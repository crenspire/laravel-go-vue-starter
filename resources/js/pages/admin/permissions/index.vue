<script setup lang="ts">
import { Form, Head, Link } from '@inertiajs/vue3';
import AdminPage from '@/components/AdminPage.vue';
import InputError from '@/components/InputError.vue';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { ask } from '@/lib/format';
import * as admin from '@/routes/admin';
import type { PermissionRow } from '@/types';

defineOptions({
    layout: {
        breadcrumbs: [
            { title: 'Administration', href: admin.dashboard() },
            { title: 'Permissions', href: admin.permissions.index() },
        ],
    },
});

defineProps<{ permissions: PermissionRow[] }>();
</script>

<template>
    <Head title="Permissions" />
    <AdminPage
        title="Permissions"
        description="The actions your code checks, such as posts.publish. Give them to roles on the roles page."
    >
        <Form
            v-bind="admin.permissions.store.form()"
            :options="{ preserveScroll: true }"
            reset-on-success
            v-slot="{ errors, processing }"
            class="flex max-w-lg items-start gap-2"
        >
            <div class="flex-1 space-y-1">
                <Input name="name" placeholder="posts.publish" aria-label="New permission" required />
                <InputError :message="errors.name" />
            </div>
            <Button :disabled="processing">Add permission</Button>
        </Form>

        <div class="rounded-lg border">
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Permission</TableHead>
                        <TableHead>Roles</TableHead>
                        <TableHead class="w-24" />
                    </TableRow>
                </TableHeader>
                <TableBody>
                    <TableRow v-for="permission in permissions" :key="permission.id">
                        <TableCell class="font-mono text-xs">{{ permission.name }}</TableCell>
                        <TableCell class="whitespace-normal">
                            <div class="flex flex-wrap gap-1">
                                <span v-if="permission.roles.length === 0" class="text-muted-foreground">—</span>
                                <Badge v-for="role in permission.roles" :key="role" variant="secondary">{{
                                    role
                                }}</Badge>
                            </div>
                        </TableCell>
                        <TableCell class="text-right">
                            <Button variant="ghost" size="sm" class="text-destructive" as-child>
                                <Link
                                    :href="admin.permissions.destroy(permission.id)"
                                    as="button"
                                    preserve-scroll
                                    :on-before="() => ask(`Delete ${permission.name}? Roles and users lose it too.`)"
                                >
                                    Delete
                                </Link>
                            </Button>
                        </TableCell>
                    </TableRow>
                </TableBody>
            </Table>
        </div>
    </AdminPage>
</template>
