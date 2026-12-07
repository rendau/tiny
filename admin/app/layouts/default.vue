<script setup lang="ts">
import type { DropdownMenuItem } from '@nuxt/ui'

const route = useRoute()
const auth = useAuth()
const profileOpen = ref(false)

const displayName = computed(() => auth.user.value?.name || auth.user.value?.username || '')
const initials = computed(() => userInitials(auth.user.value?.name, auth.user.value?.username))

const userMenu = computed<DropdownMenuItem[][]>(() => [
  [{
    label: displayName.value,
    description: auth.isAdmin.value ? 'Администратор' : 'Участник',
    type: 'label',
  }],
  [
    { label: 'Профиль и пароль', icon: 'i-lucide-key-round', onSelect: () => { profileOpen.value = true } },
    { label: 'Выйти', icon: 'i-lucide-log-out', onSelect: () => auth.logout() },
  ],
])

function inSection(to: string): boolean {
  return route.path === to || route.path.startsWith(`${to}/`)
}

const navItems = computed(() => [
  { label: 'Ссылки', icon: 'i-lucide-link', to: '/links', active: inSection('/links') },
  ...(auth.isAdmin.value
    ? [
        { label: 'Ключи', icon: 'i-lucide-key', to: '/keys', active: inSection('/keys') },
        { label: 'Люди', icon: 'i-lucide-users', to: '/users', active: inSection('/users') },
      ]
    : []),
])
</script>

<template>
  <div class="flex min-h-screen flex-col bg-(--app-canvas)">
    <header class="sticky top-0 z-30 border-b border-default bg-default/95 backdrop-blur">
      <div class="mx-auto flex h-14 max-w-[1440px] items-center gap-3 px-4 sm:gap-5 sm:px-6">
        <NuxtLink to="/links" class="flex shrink-0 items-center gap-2 font-bold tracking-tight text-highlighted">
          <AppLogo class="size-6" />
          <span>tiny</span>
        </NuxtLink>

        <nav aria-label="Разделы" class="flex min-w-0 items-center gap-1 overflow-x-auto">
          <NuxtLink
            v-for="item in navItems"
            :key="item.to"
            :to="item.to"
            class="inline-flex shrink-0 items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-sm font-medium whitespace-nowrap transition-colors"
            :class="item.active
              ? 'bg-(--app-primary-soft) text-(--app-primary-text)'
              : 'text-muted hover:bg-muted hover:text-highlighted'"
          >
            <UIcon :name="item.icon" class="size-4 shrink-0" />
            <span>{{ item.label }}</span>
          </NuxtLink>
        </nav>

        <div class="ms-auto flex shrink-0 items-center gap-2">
          <ThemeToggle />

          <UDropdownMenu :items="userMenu" :content="{ align: 'end' }">
            <button
              type="button"
              class="inline-flex items-center gap-2 rounded-full border border-default bg-elevated/80 py-1 ps-1 pe-1 text-sm text-highlighted transition-colors hover:border-accented hover:bg-elevated sm:pe-3"
              :aria-label="`Профиль: ${displayName}`"
            >
              <span class="flex size-6 shrink-0 items-center justify-center rounded-full bg-primary text-[11px] font-semibold text-inverted">
                {{ initials }}
              </span>
              <span class="hidden max-w-36 truncate text-xs font-medium sm:inline">{{ displayName }}</span>
            </button>
          </UDropdownMenu>
        </div>
      </div>
    </header>

    <main class="mx-auto w-full max-w-[1440px] flex-1 px-4 py-5 sm:px-6 sm:py-6">
      <slot />
    </main>

    <ProfileModal v-model:open="profileOpen" />
  </div>
</template>
