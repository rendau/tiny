<script setup lang="ts">
// Пустое состояние списка/секции: иконка + текст + опциональное действие
// (слот). Не «дыра», а объяснение, что тут будет и как это получить.
defineProps<{
  icon?: string
  title: string
  description?: string
}>()
</script>

<template>
  <div class="app-surface flex flex-col items-center gap-2.5 rounded-xl px-6 py-12 text-center">
    <div v-if="icon" class="flex size-11 items-center justify-center rounded-full bg-elevated text-dimmed">
      <UIcon :name="icon" class="size-5" />
    </div>
    <p class="text-sm font-medium text-highlighted">{{ title }}</p>
    <p v-if="description" class="max-w-md text-xs text-muted">{{ description }}</p>
    <div v-if="$slots.default" class="mt-1">
      <slot />
    </div>
  </div>
</template>
