<script setup lang="ts">
import { Form } from '@inertiajs/vue3';
import Heading from '@/components/Heading.vue';
import InputError from '@/components/InputError.vue';
import PasswordInput from '@/components/PasswordInput.vue';
import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { logoutOtherDevices } from '@/routes/security';
</script>

<template>
    <div class="space-y-6">
        <Heading
            variant="small"
            title="Other devices"
            description="Log out of your account on every other browser and device"
        />
        <Form
            v-bind="logoutOtherDevices.form()"
            :options="{ preserveScroll: true }"
            reset-on-success
            reset-on-error
            v-slot="{ errors, processing }"
            class="space-y-4"
        >
            <div class="grid gap-2">
                <Label for="other_devices_password">Password</Label>
                <PasswordInput
                    id="other_devices_password"
                    name="password"
                    autocomplete="current-password"
                    placeholder="Your current password"
                />
                <InputError :message="errors.password" />
            </div>
            <Button variant="outline" :disabled="processing">Log out other devices</Button>
        </Form>
    </div>
</template>
