<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';
import { Button } from '@/components/ui/button';
import { home } from '@/routes';

defineProps<{
    error: {
        status: number;
        message: string;
    };
}>();
</script>

<template>
    <Head :title="`${error.status}`" />
    <div class="flex min-h-screen flex-col items-center justify-center gap-6 bg-background px-6 text-foreground">
        <main class="flex items-center gap-4 text-muted-foreground">
            <span class="border-r pr-4 text-lg font-medium text-foreground">{{ error.status }}</span>
            <p class="text-sm">{{ error.message }}</p>
        </main>
        <Button variant="outline" as-child>
            <Link :href="home()">Go home</Link>
        </Button>
    </div>
</template>
