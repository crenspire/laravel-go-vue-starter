<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';
import { Activity as ActivityIcon, KeyRound, ShieldCheck, ShieldOff } from '@lucide/vue';
import ActivityList from '@/components/ActivityList.vue';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { dashboard } from '@/routes';
import * as apiTokens from '@/routes/api-tokens';
import { edit as editSecurity } from '@/routes/security';
import type { Activity } from '@/types';

defineOptions({
    layout: {
        breadcrumbs: [{ title: 'Dashboard', href: dashboard() }],
    },
});

defineProps<{
    stats: { activities: number; tokens: number; twoFactor: boolean };
    recentActivity: Activity[];
}>();
</script>

<template>
    <Head title="Dashboard" />
    <div class="flex h-full flex-1 flex-col gap-4 overflow-x-auto rounded-xl p-4">
        <div class="grid auto-rows-min gap-4 md:grid-cols-3">
            <Card>
                <CardHeader>
                    <CardDescription class="flex items-center gap-2"
                        ><ActivityIcon class="size-4" /> Your activity</CardDescription
                    >
                    <CardTitle class="text-3xl">{{ stats.activities }}</CardTitle>
                </CardHeader>
                <CardContent class="text-sm text-muted-foreground">Actions recorded on your account.</CardContent>
            </Card>
            <Card>
                <CardHeader>
                    <CardDescription class="flex items-center gap-2"
                        ><KeyRound class="size-4" /> API tokens</CardDescription
                    >
                    <CardTitle class="text-3xl">{{ stats.tokens }}</CardTitle>
                </CardHeader>
                <CardContent>
                    <Button variant="link" class="h-auto p-0" as-child>
                        <Link :href="apiTokens.index()">Manage tokens</Link>
                    </Button>
                </CardContent>
            </Card>
            <Card>
                <CardHeader>
                    <CardDescription class="flex items-center gap-2">
                        <ShieldCheck v-if="stats.twoFactor" class="size-4" />
                        <ShieldOff v-else class="size-4" />
                        Two-factor authentication
                    </CardDescription>
                    <CardTitle class="text-3xl">{{ stats.twoFactor ? 'On' : 'Off' }}</CardTitle>
                </CardHeader>
                <CardContent>
                    <Button variant="link" class="h-auto p-0" as-child>
                        <Link :href="editSecurity()">{{ stats.twoFactor ? 'Security settings' : 'Turn it on' }}</Link>
                    </Button>
                </CardContent>
            </Card>
        </div>
        <Card class="flex-1">
            <CardHeader>
                <CardTitle>Recent activity</CardTitle>
                <CardDescription>The latest things you did.</CardDescription>
            </CardHeader>
            <CardContent>
                <ActivityList :activities="recentActivity" :show-causer="false" />
            </CardContent>
        </Card>
    </div>
</template>
