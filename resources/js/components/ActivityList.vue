<script setup lang="ts">
import { Badge } from '@/components/ui/badge';
import { formatDate, timeAgo } from '@/lib/format';
import type { Activity } from '@/types';

withDefaults(defineProps<{ activities: Activity[]; showCauser?: boolean }>(), { showCauser: true });
</script>

<template>
    <p v-if="activities.length === 0" class="py-6 text-center text-sm text-muted-foreground">Nothing yet.</p>
    <ul v-else class="divide-y">
        <li v-for="activity in activities" :key="activity.id" class="flex items-start justify-between gap-4 py-3">
            <div class="min-w-0 space-y-1">
                <p class="text-sm">
                    <span v-if="showCauser" class="font-medium">{{ activity.causer?.name ?? 'System' }} </span>
                    {{ activity.description }}
                </p>
                <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                    <Badge variant="secondary">{{ activity.log_name }}</Badge>
                    <Badge v-if="activity.event" variant="outline">{{ activity.event }}</Badge>
                    <span v-if="activity.subject_type">{{ activity.subject_type }} #{{ activity.subject_id }}</span>
                </div>
            </div>
            <time class="shrink-0 text-xs text-muted-foreground" :title="formatDate(activity.created_at)">
                {{ timeAgo(activity.created_at) }}
            </time>
        </li>
    </ul>
</template>
