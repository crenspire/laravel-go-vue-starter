<script setup lang="ts">
import { Form, Head, Link, usePage } from '@inertiajs/vue3';
import { Check, Copy, KeyRound } from '@lucide/vue';
import { useClipboard } from '@vueuse/core';
import { computed } from 'vue';
import Heading from '@/components/Heading.vue';
import InputError from '@/components/InputError.vue';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { ask, timeAgo } from '@/lib/format';
import { destroy, index, store } from '@/routes/api-tokens';
import type { ApiToken } from '@/types';

defineOptions({
    layout: {
        breadcrumbs: [{ title: 'API tokens', href: index() }],
    },
});

defineProps<{
    tokens: ApiToken[];
    abilities: string[];
}>();

const page = usePage();
const plainText = computed(() => (typeof page.flash?.token === 'string' ? page.flash.token : null));
const { copy, copied } = useClipboard();
</script>

<template>
    <Head title="API tokens" />

    <h1 class="sr-only">API tokens</h1>

    <div class="space-y-6">
        <Heading
            variant="small"
            title="Create an API token"
            description="Tokens let other apps and scripts call the API as you. Send one in the Authorization: Bearer header."
        />

        <Alert v-if="plainText">
            <KeyRound />
            <AlertTitle>Copy your new token now</AlertTitle>
            <AlertDescription>
                <p>For your security, it won't be shown again.</p>
                <div class="mt-2 flex w-full items-center gap-2">
                    <code class="flex-1 truncate rounded bg-muted px-2 py-1 font-mono text-xs">{{ plainText }}</code>
                    <Button type="button" size="icon" variant="outline" @click="copy(plainText)">
                        <Check v-if="copied" />
                        <Copy v-else />
                    </Button>
                </div>
            </AlertDescription>
        </Alert>

        <Form
            v-bind="store.form()"
            :options="{ preserveScroll: true }"
            reset-on-success
            v-slot="{ errors, processing }"
            class="space-y-6"
        >
            <div class="grid gap-2">
                <Label for="name">Name</Label>
                <Input id="name" name="name" placeholder="Deploy script" required />
                <InputError :message="errors.name" />
            </div>

            <div class="grid gap-2">
                <Label>Abilities</Label>
                <div class="flex flex-wrap gap-4">
                    <label v-for="ability in abilities" :key="ability" class="flex items-center gap-2 text-sm">
                        <Checkbox name="abilities[]" :value="ability" :default-value="ability === 'read'" />
                        {{ ability }}
                    </label>
                </div>
                <InputError :message="errors.abilities" />
            </div>

            <Button :disabled="processing">Create token</Button>
        </Form>
    </div>

    <div class="space-y-6">
        <Heading variant="small" title="Your tokens" description="Delete a token to stop it working right away." />

        <p v-if="tokens.length === 0" class="text-sm text-muted-foreground">You don't have any tokens yet.</p>
        <ul v-else class="divide-y rounded-lg border">
            <li v-for="token in tokens" :key="token.id" class="flex items-center justify-between gap-4 p-4">
                <div class="min-w-0 space-y-1">
                    <p class="font-medium">{{ token.name }}</p>
                    <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                        <Badge v-for="ability in token.abilities" :key="ability" variant="secondary">{{
                            ability
                        }}</Badge>
                        <span>Last used {{ timeAgo(token.last_used_at).toLowerCase() }}</span>
                        <span v-if="token.expires_at">· Expires {{ timeAgo(token.expires_at) }}</span>
                    </div>
                </div>
                <Button variant="ghost" size="sm" class="text-destructive" as-child>
                    <Link
                        :href="destroy(token.id)"
                        as="button"
                        preserve-scroll
                        :on-before="() => ask(`Delete the token “${token.name}”?`)"
                    >
                        Delete
                    </Link>
                </Button>
            </li>
        </ul>
    </div>
</template>
