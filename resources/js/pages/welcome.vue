<script setup lang="ts">
import { Head, Link, usePage } from '@inertiajs/vue3';
import {
    Activity,
    DatabaseBackup,
    FileImage,
    KeyRound,
    Palette,
    ShieldCheck,
    Smartphone,
    UserRoundCog,
} from '@lucide/vue';
import AppLogoIcon from '@/components/AppLogoIcon.vue';
import { Button } from '@/components/ui/button';
import { dashboard, login, register } from '@/routes';

withDefaults(defineProps<{ canRegister?: boolean }>(), { canRegister: true });

const page = usePage();

const features = [
    {
        icon: ShieldCheck,
        title: 'Roles & permissions',
        text: 'Roles, direct permissions, a super admin, and route middleware.',
    },
    {
        icon: Smartphone,
        title: 'Two-factor authentication',
        text: 'Authenticator apps, recovery codes, and password confirmation.',
    },
    { icon: UserRoundCog, title: 'Admin panel', text: 'Manage users and roles, and impersonate users to help them.' },
    { icon: Activity, title: 'Activity log', text: 'Every change to your models, with who made it and when.' },
    { icon: KeyRound, title: 'API tokens', text: 'Personal access tokens with abilities for your API.' },
    { icon: FileImage, title: 'Media library', text: 'Avatars and file uploads with image conversions.' },
    {
        icon: DatabaseBackup,
        title: 'Backups & insight',
        text: 'Scheduled backups and a debug dashboard for requests and queries.',
    },
    { icon: Palette, title: 'shadcn-vue', text: 'Accessible components, a sidebar layout, and dark mode.' },
];
</script>

<template>
    <Head title="Welcome" />
    <div class="flex min-h-screen flex-col bg-background text-foreground">
        <header class="mx-auto flex w-full max-w-6xl items-center justify-between px-6 py-5">
            <div class="flex items-center gap-2 font-semibold">
                <AppLogoIcon class="size-7 fill-current" />
                <span>{{ page.props.name }}</span>
            </div>
            <nav class="flex items-center gap-2">
                <Button v-if="page.props.auth.user" as-child>
                    <Link :href="dashboard()">Dashboard</Link>
                </Button>
                <template v-else>
                    <Button variant="ghost" as-child>
                        <Link :href="login()">Log in</Link>
                    </Button>
                    <Button v-if="canRegister" as-child>
                        <Link :href="register()">Get started</Link>
                    </Button>
                </template>
            </nav>
        </header>

        <main class="mx-auto flex w-full max-w-6xl flex-1 flex-col gap-16 px-6 py-16">
            <section class="max-w-2xl space-y-6">
                <h1 class="text-4xl font-semibold tracking-tight text-balance sm:text-5xl">
                    Start your next app with everything already wired up.
                </h1>
                <p class="text-lg text-muted-foreground">
                    Authentication, two-factor, an admin panel, roles and permissions, and more, built on crenspire's
                    community packages. Change anything; it's your code now.
                </p>
                <div class="flex flex-wrap gap-3">
                    <Button size="lg" as-child>
                        <Link :href="page.props.auth.user ? dashboard() : canRegister ? register() : login()">
                            {{
                                page.props.auth.user
                                    ? 'Go to your dashboard'
                                    : canRegister
                                      ? 'Create an account'
                                      : 'Log in'
                            }}
                        </Link>
                    </Button>
                    <Button size="lg" variant="outline" as-child>
                        <a href="https://github.com/crenspire" target="_blank" rel="noreferrer">View the packages</a>
                    </Button>
                </div>
            </section>

            <section class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                <div v-for="feature in features" :key="feature.title" class="rounded-xl border bg-card p-5 shadow-xs">
                    <component :is="feature.icon" class="mb-3 size-5 text-muted-foreground" />
                    <h2 class="font-medium">{{ feature.title }}</h2>
                    <p class="mt-1 text-sm text-muted-foreground">{{ feature.text }}</p>
                </div>
            </section>
        </main>

        <footer class="mx-auto w-full max-w-6xl px-6 py-8 text-sm text-muted-foreground">
            Built with Laravel, Inertia, and shadcn-vue.
        </footer>
    </div>
</template>
