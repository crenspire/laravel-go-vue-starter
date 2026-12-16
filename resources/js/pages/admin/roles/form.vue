<script setup lang="ts">
import { Form, Head, Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import AdminPage from '@/components/AdminPage.vue';
import InputError from '@/components/InputError.vue';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import * as admin from '@/routes/admin';
import type { Role } from '@/types';

defineOptions({
    layout: {
        breadcrumbs: [
            { title: 'Administration', href: admin.dashboard() },
            { title: 'Roles', href: admin.roles.index() },
        ],
    },
});

const props = defineProps<{
    role: Role | null;
    permissions: string[];
}>();

const title = computed(() => (props.role ? `Edit ${props.role.name}` : 'New role'));
const action = computed(() => (props.role ? admin.roles.update.form(props.role.id) : admin.roles.store.form()));
const superAdmin = computed(() => props.role?.name === 'super-admin');

// Groups `users.view`, `users.create`… under `users`.
const groups = computed(() => {
    const map = new Map<string, string[]>();
    for (const permission of props.permissions) {
        const key = permission.includes('.') ? permission.split('.')[0] : 'other';
        map.set(key, [...(map.get(key) ?? []), permission]);
    }

    return [...map.entries()];
});
</script>

<template>
    <Head :title="title" />
    <AdminPage :title="title">
        <Form
            v-bind="action"
            :options="{ preserveScroll: true }"
            v-slot="{ errors, processing }"
            class="max-w-3xl space-y-6"
        >
            <Card>
                <CardContent class="grid gap-2 pt-6">
                    <Label for="name">Name</Label>
                    <Input
                        id="name"
                        name="name"
                        :default-value="role?.name"
                        placeholder="editor"
                        required
                        :readonly="superAdmin"
                    />
                    <InputError :message="errors.name" />
                </CardContent>
            </Card>

            <Card>
                <CardHeader>
                    <CardTitle>Permissions</CardTitle>
                    <CardDescription>
                        {{
                            superAdmin
                                ? 'The super-admin role passes every check, whatever it has here.'
                                : 'What users with this role may do.'
                        }}
                    </CardDescription>
                </CardHeader>
                <CardContent class="grid gap-6 sm:grid-cols-2">
                    <fieldset v-for="[name, items] in groups" :key="name" class="space-y-2">
                        <legend class="mb-1 text-sm font-medium capitalize">{{ name }}</legend>
                        <label v-for="permission in items" :key="permission" class="flex items-center gap-2 text-sm">
                            <Checkbox
                                name="permissions[]"
                                :value="permission"
                                :default-value="role?.permissions.includes(permission) ?? false"
                            />
                            {{ permission }}
                        </label>
                    </fieldset>
                    <InputError :message="errors.permissions" />
                </CardContent>
            </Card>

            <div class="flex items-center gap-2">
                <Button :disabled="processing">{{ role ? 'Save changes' : 'Create role' }}</Button>
                <Button variant="ghost" as-child>
                    <Link :href="admin.roles.index()">Cancel</Link>
                </Button>
            </div>
        </Form>
    </AdminPage>
</template>
