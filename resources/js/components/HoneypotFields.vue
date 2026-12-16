<script setup lang="ts">
import { usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

type Honeypot = {
    enabled: boolean;
    nameFieldName: string;
    validFromFieldName: string;
    encryptedValidFrom: string;
};

// The honeypot package's two fields, for forms that guests submit. People never see or fill the
// first one; bots that fill every field, or submit faster than a person could, are turned away.
const page = usePage();
const honeypot = computed(() => page.props.honeypot as Honeypot | undefined);
</script>

<template>
    <div v-if="honeypot?.enabled" aria-hidden="true" class="absolute -left-[9999px] h-0 w-0 overflow-hidden">
        <input type="text" :name="honeypot.nameFieldName" value="" tabindex="-1" autocomplete="off" />
        <input type="hidden" :name="honeypot.validFromFieldName" :value="honeypot.encryptedValidFrom" />
    </div>
</template>
