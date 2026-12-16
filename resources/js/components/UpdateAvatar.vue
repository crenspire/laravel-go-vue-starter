<script setup lang="ts">
import { Form, Link, usePage } from '@inertiajs/vue3';
import { ref } from 'vue';
import Heading from '@/components/Heading.vue';
import InputError from '@/components/InputError.vue';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Button } from '@/components/ui/button';
import { getInitials } from '@/composables/useInitials';
import { destroyAvatar, updateAvatar } from '@/routes/profile';

const page = usePage();
const input = ref<HTMLInputElement | null>(null);
const preview = ref<string | null>(null);

function choose(event: Event) {
    const file = (event.target as HTMLInputElement).files?.[0];
    preview.value = file ? URL.createObjectURL(file) : null;
}
</script>

<template>
    <div class="space-y-6">
        <Heading variant="small" title="Avatar" description="A picture that shows next to your name" />

        <Form
            v-bind="updateAvatar.form()"
            :options="{ preserveScroll: true }"
            reset-on-success
            @success="preview = null"
            v-slot="{ errors, processing }"
            class="flex items-center gap-6"
        >
            <Avatar class="size-16">
                <AvatarImage
                    v-if="preview ?? page.props.auth.user.avatar"
                    :src="(preview ?? page.props.auth.user.avatar)!"
                    :alt="page.props.auth.user.name"
                />
                <AvatarFallback class="text-lg">{{ getInitials(page.props.auth.user.name) }}</AvatarFallback>
            </Avatar>
            <div class="space-y-2">
                <input
                    ref="input"
                    type="file"
                    name="avatar"
                    accept="image/png,image/jpeg,image/webp,image/gif"
                    class="hidden"
                    @change="choose"
                />
                <div class="flex flex-wrap items-center gap-2">
                    <Button type="button" variant="outline" size="sm" @click="input?.click()">Choose a picture</Button>
                    <Button v-if="preview" type="submit" size="sm" :disabled="processing">Upload</Button>
                    <Button v-if="!preview && page.props.auth.user.avatar" variant="ghost" size="sm" as-child>
                        <Link :href="destroyAvatar()" as="button" preserve-scroll>Remove</Link>
                    </Button>
                </div>
                <p class="text-xs text-muted-foreground">PNG, JPG, WebP, or GIF, up to 2 MB.</p>
                <InputError :message="errors.avatar" />
            </div>
        </Form>
    </div>
</template>
