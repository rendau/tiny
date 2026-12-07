<!-- Вход и первый запуск: меню нет -->
<template>
  <div class="relative flex min-h-screen items-center justify-center bg-(--app-canvas) p-4">
    <div class="absolute top-4 right-4">
      <ThemeToggle show-label />
    </div>
    <div class="w-full max-w-sm space-y-5">
      <div class="flex flex-col items-center gap-2 text-center">
        <AppLogo class="size-9" />
        <div class="text-lg font-bold tracking-tight text-highlighted">tiny</div>
        <p class="text-xs text-dimmed">управление короткими ссылками</p>
      </div>
      <div class="app-surface rounded-xl p-6">
        <slot />
      </div>
    </div>
  </div>
</template>
