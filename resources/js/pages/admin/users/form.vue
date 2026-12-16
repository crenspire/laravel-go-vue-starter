<script setup lang="ts">
import { Form, Head, Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import AdminPage from '@/components/AdminPage.vue';
import InputError from '@/components/InputError.vue';
import PasswordInput from '@/components/PasswordInput.vue';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import * as admin from '@/routes/admin';
import type { AdminUser } from '@/types';

defineOptions({
    layout: {
        breadcrumbs: [
            { title: 'Administration', href: admin.dashboard() },
            { title: 'Users', href: admin.users.index() },
        ],
    },
});

const props = defineProps<{
    user: AdminUser | null;
    roles: string[];
}>();

const title = computed(() => (props.user ? `Edit ${props.user.name}` : 'New user'));
const action = computed(() => (props.user ? admin.users.update.form(props.user.id) : admin.users.store.form()));
</script>

<template>
    <Head :title="title" />
    <AdminPage :title="title" :description="user ? user.email : 'Create an account for someone.'">
        <Form
            v-bind="action"
            :options="{ preserveScroll: true }"
            v-slot="{ errors, processing }"
            class="max-w-2xl space-y-6"
        >
            <Card>
                <CardHeader><CardTitle>Account</CardTitle></CardHeader>
                <CardContent class="space-y-4">
                    <div class="grid gap-2">
                        <Label for="name">Name</Label>
                        <Input id="name" name="name" :default-value="user?.name" required />
                        <InputError :message="errors.name" />
                    </div>
                    <div class="grid gap-2">
                        <Label for="email">Email address</Label>
                        <Input id="email" name="email" type="email" :default-value="user?.email" required />
                        <InputError :message="errors.email" />
                    </div>
                    <label class="flex items-center gap-2 text-sm">
                        <Checkbox name="verified" :default-value="user ? user.email_verified_at !== null : true" />
                        Email address is verified
                    </label>
                </CardContent>
            </Card>

            <Card>
                <CardHeader>
                    <CardTitle>Password</CardTitle>
                    <CardDescription v-if="user">Leave blank to keep the current password.</CardDescription>
                </CardHeader>
                <CardContent class="grid gap-4 sm:grid-cols-2">
                    <div class="grid gap-2">
                        <Label for="password">Password</Label>
                        <PasswordInput id="password" name="password" autocomplete="new-password" :required="!user" />
                        <InputError :message="errors.password" />
                    </div>
                    <div class="grid gap-2">
                        <Label for="password_confirmation">Confirm password</Label>
                        <PasswordInput
                            id="password_confirmation"
                            name="password_confirmation"
                            autocomplete="new-password"
                            :required="!user"
                        />
                        <InputError :message="errors.password_confirmation" />
                    </div>
                </CardContent>
            </Card>

            <Card>
                <CardHeader>
                    <CardTitle>Roles</CardTitle>
                    <CardDescription>What this user may do.</CardDescription>
                </CardHeader>
                <CardContent class="grid gap-3 sm:grid-cols-2">
                    <label v-for="role in roles" :key="role" class="flex items-center gap-2 text-sm">
                        <Checkbox name="roles[]" :value="role" :default-value="user?.roles.includes(role) ?? false" />
                        {{ role }}
                    </label>
                    <InputError :message="errors.roles" />
                </CardContent>
            </Card>

            <div class="flex items-center gap-2">
                <Button :disabled="processing">{{ user ? 'Save changes' : 'Create user' }}</Button>
                <Button variant="ghost" as-child>
                    <Link :href="admin.users.index()">Cancel</Link>
                </Button>
            </div>
        </Form>
    </AdminPage>
</template>
