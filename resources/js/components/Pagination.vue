<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { ChevronLeft, ChevronRight } from '@lucide/vue';
import { Button } from '@/components/ui/button';
import type { Paginated } from '@/types';

const props = defineProps<{
    page: Paginated<unknown>;
    // The current query string values to keep, such as filters.
    query?: Record<string, string | number | null | undefined>;
}>();

function pageUrl(page: number): string {
    const params = new URLSearchParams();
    for (const [key, value] of Object.entries(props.query ?? {})) {
        if (value !== undefined && value !== null && value !== '') {
            params.set(key, String(value));
        }
    }
    params.set('page', String(page));

    return `${window.location.pathname}?${params.toString()}`;
}
</script>

<template>
    <p v-if="page.last_page <= 1" class="text-sm text-muted-foreground">
        {{ page.total }} {{ page.total === 1 ? 'result' : 'results' }}
    </p>
    <div v-else class="flex items-center justify-between gap-4">
        <p class="text-sm text-muted-foreground">Showing {{ page.from ?? 0 }}–{{ page.to ?? 0 }} of {{ page.total }}</p>
        <div class="flex items-center gap-2">
            <Button variant="outline" size="sm" :disabled="page.current_page <= 1" :as-child="page.current_page > 1">
                <Link
                    v-if="page.current_page > 1"
                    :href="pageUrl(page.current_page - 1)"
                    preserve-scroll
                    preserve-state
                >
                    <ChevronLeft /> Previous
                </Link>
                <template v-else><ChevronLeft /> Previous</template>
            </Button>
            <span class="text-sm text-muted-foreground">Page {{ page.current_page }} of {{ page.last_page }}</span>
            <Button
                variant="outline"
                size="sm"
                :disabled="page.current_page >= page.last_page"
                :as-child="page.current_page < page.last_page"
            >
                <Link
                    v-if="page.current_page < page.last_page"
                    :href="pageUrl(page.current_page + 1)"
                    preserve-scroll
                    preserve-state
                >
                    Next <ChevronRight />
                </Link>
                <template v-else>Next <ChevronRight /></template>
            </Button>
        </div>
    </div>
</template>
