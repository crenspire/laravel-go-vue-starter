<script setup lang="ts">
import { Form, Head } from '@inertiajs/vue3';
import AdminPage from '@/components/AdminPage.vue';
import InputError from '@/components/InputError.vue';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import * as admin from '@/routes/admin';

defineOptions({
    layout: {
        breadcrumbs: [
            { title: 'Administration', href: admin.dashboard() },
            { title: 'Settings', href: admin.settings.edit() },
        ],
    },
});

defineProps<{
    settings: { site_name: string; registration_enabled: boolean; announcement: string | null };
}>();
</script>

<template>
    <Head title="Application settings" />
    <AdminPage
        title="Application settings"
        description="Stored in the database by the settings package, so you can change them without a deploy."
    >
        <Form
            v-bind="admin.settings.update.form()"
            :options="{ preserveScroll: true }"
            v-slot="{ errors, processing }"
            class="max-w-2xl space-y-6"
        >
            <Card>
                <CardHeader><CardTitle>General</CardTitle></CardHeader>
                <CardContent class="space-y-4">
                    <div class="grid gap-2">
                        <Label for="site_name">Site name</Label>
                        <Input id="site_name" name="site_name" :default-value="settings.site_name" required />
                        <InputError :message="errors.site_name" />
                    </div>
                    <label class="flex items-center gap-2 text-sm">
                        <Checkbox name="registration_enabled" :default-value="settings.registration_enabled" />
                        Let new people create accounts
                    </label>
                </CardContent>
            </Card>
            <Card>
                <CardHeader>
                    <CardTitle>Announcement</CardTitle>
                    <CardDescription
                        >Shown in a banner above every page of the app. Leave blank to hide it.</CardDescription
                    >
                </CardHeader>
                <CardContent class="grid gap-2">
                    <Textarea name="announcement" :default-value="settings.announcement ?? ''" :rows="3" />
                    <InputError :message="errors.announcement" />
                </CardContent>
            </Card>
            <Button :disabled="processing">Save settings</Button>
        </Form>
    </AdminPage>
</template>
