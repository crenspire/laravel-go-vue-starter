<script setup lang="ts">
import { Form, Head } from '@inertiajs/vue3';
import { DatabaseBackup } from '@lucide/vue';
import AdminPage from '@/components/AdminPage.vue';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { formatBytes, formatDate, timeAgo } from '@/lib/format';
import * as admin from '@/routes/admin';
import type { Backup } from '@/types';

defineOptions({
    layout: {
        breadcrumbs: [
            { title: 'Administration', href: admin.dashboard() },
            { title: 'Backups', href: admin.backups.index() },
        ],
    },
});

defineProps<{ backups: Backup[] }>();
</script>

<template>
    <Head title="Backups" />
    <AdminPage
        title="Backups"
        description="Database and file backups made by the backup package. A backup also runs every night on the scheduler."
    >
        <template #actions>
            <Form v-bind="admin.backups.store.form()" :options="{ preserveScroll: true }" v-slot="{ processing }">
                <Button :disabled="processing"><DatabaseBackup /> Back up now</Button>
            </Form>
        </template>

        <div class="rounded-lg border">
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Backup</TableHead>
                        <TableHead>Disk</TableHead>
                        <TableHead class="text-right">Size</TableHead>
                        <TableHead>Made</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    <TableRow v-if="backups.length === 0">
                        <TableCell :colspan="4" class="py-10 text-center text-muted-foreground"
                            >No backups yet.</TableCell
                        >
                    </TableRow>
                    <TableRow v-for="backup in backups" :key="`${backup.disk}:${backup.path}`">
                        <TableCell class="font-mono text-xs">{{ backup.path }}</TableCell>
                        <TableCell><Badge variant="secondary">{{ backup.disk }}</Badge></TableCell>
                        <TableCell class="text-right">{{ formatBytes(backup.size) }}</TableCell>
                        <TableCell class="text-muted-foreground" :title="formatDate(backup.created_at)">
                            {{ timeAgo(backup.created_at) }}
                        </TableCell>
                    </TableRow>
                </TableBody>
            </Table>
        </div>
    </AdminPage>
</template>
