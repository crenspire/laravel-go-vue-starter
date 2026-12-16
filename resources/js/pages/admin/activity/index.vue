<script setup lang="ts">
import { Head, router } from '@inertiajs/vue3';
import { Search } from '@lucide/vue';
import { ref } from 'vue';
import AdminPage from '@/components/AdminPage.vue';
import Pagination from '@/components/Pagination.vue';
import { Badge } from '@/components/ui/badge';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { formatDate, timeAgo } from '@/lib/format';
import * as admin from '@/routes/admin';
import type { Activity, Paginated } from '@/types';

defineOptions({
    layout: {
        breadcrumbs: [
            { title: 'Administration', href: admin.dashboard() },
            { title: 'Activity', href: admin.activity.index() },
        ],
    },
});

type Filters = { log: string | null; search: string | null };

const props = defineProps<{
    activities: Paginated<Activity>;
    logs: string[];
    filters: Filters;
}>();

const search = ref(props.filters.search ?? '');

function apply(next: Partial<Filters>) {
    router.get(
        admin.activity.index.url(),
        { search: search.value || undefined, log: props.filters.log || undefined, ...next },
        { preserveState: true, preserveScroll: true, replace: true },
    );
}

function setLog(value: unknown) {
    apply({ log: value === 'all' ? null : String(value) });
}

function changes(properties: Record<string, unknown>): string | null {
    const attributes = properties.attributes as Record<string, unknown> | undefined;

    return attributes ? Object.keys(attributes).join(', ') : null;
}
</script>

<template>
    <Head title="Activity" />
    <AdminPage title="Activity" description="Everything the activity log has recorded, newest first.">
        <div class="flex flex-wrap items-center gap-2">
            <form class="relative w-full max-w-sm" @submit.prevent="apply({ search: search || null })">
                <Search class="absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
                <Input v-model="search" placeholder="Search descriptions" class="pl-8" />
            </form>
            <Select :model-value="filters.log ?? 'all'" @update:model-value="setLog">
                <SelectTrigger class="w-44">
                    <SelectValue placeholder="All logs" />
                </SelectTrigger>
                <SelectContent>
                    <SelectItem value="all">All logs</SelectItem>
                    <SelectItem v-for="log in logs" :key="log" :value="log">{{ log }}</SelectItem>
                </SelectContent>
            </Select>
        </div>

        <div class="rounded-lg border">
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Description</TableHead>
                        <TableHead>By</TableHead>
                        <TableHead>Subject</TableHead>
                        <TableHead>Log</TableHead>
                        <TableHead>When</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    <TableRow v-if="activities.data.length === 0">
                        <TableCell :colspan="5" class="py-10 text-center text-muted-foreground">
                            Nothing recorded yet.
                        </TableCell>
                    </TableRow>
                    <TableRow v-for="activity in activities.data" :key="activity.id">
                        <TableCell class="whitespace-normal">
                            <p>{{ activity.description }}</p>
                            <p v-if="changes(activity.properties)" class="text-xs text-muted-foreground">
                                Changed {{ changes(activity.properties) }}
                            </p>
                        </TableCell>
                        <TableCell>
                            <template v-if="activity.causer">{{ activity.causer.name }}</template>
                            <span v-else class="text-muted-foreground">System</span>
                        </TableCell>
                        <TableCell class="text-muted-foreground">
                            {{ activity.subject_type ? `${activity.subject_type} #${activity.subject_id}` : '—' }}
                        </TableCell>
                        <TableCell>
                            <div class="flex gap-1">
                                <Badge variant="secondary">{{ activity.log_name }}</Badge>
                                <Badge v-if="activity.event" variant="outline">{{ activity.event }}</Badge>
                            </div>
                        </TableCell>
                        <TableCell class="text-muted-foreground" :title="formatDate(activity.created_at)">
                            {{ timeAgo(activity.created_at) }}
                        </TableCell>
                    </TableRow>
                </TableBody>
            </Table>
        </div>

        <Pagination :page="activities" :query="{ search: filters.search, log: filters.log }" />
    </AdminPage>
</template>
