<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { Megaphone, UserRoundX } from '@lucide/vue';
import { leaveImpersonation } from '@/routes';

const page = usePage();
</script>

<template>
    <div
        v-if="page.props.auth?.impersonating"
        class="flex items-center justify-between gap-3 bg-amber-500 px-4 py-2 text-sm font-medium text-amber-950"
    >
        <span class="flex items-center gap-2">
            <UserRoundX class="size-4" />
            You're impersonating {{ page.props.auth.user.name }}.
        </span>
        <Link :href="leaveImpersonation()" as="button" class="underline underline-offset-4">Leave impersonation</Link>
    </div>
    <div
        v-if="page.props.features?.announcement"
        class="flex items-center gap-2 border-b bg-muted px-4 py-2 text-sm text-muted-foreground"
    >
        <Megaphone class="size-4 shrink-0" />
        <span>{{ page.props.features.announcement }}</span>
    </div>
</template>
