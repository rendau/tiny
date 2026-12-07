<script setup lang="ts">
import type { DropdownMenuItem } from '@nuxt/ui'

// Переключатель темы: светлая, тёмная или по настройкам ОС (значение хранится в браузере).
defineProps<{
  showLabel?: boolean
}>()

const colorMode = useColorMode()

const currentIcon = computed(() => (colorMode.value === 'dark' ? 'i-lucide-moon' : 'i-lucide-sun'))
const currentLabel = computed(() => {
  if (colorMode.preference === 'system')
    return 'Тема'
  return colorMode.value === 'dark' ? 'Тёмная' : 'Светлая'
})

const items = computed<DropdownMenuItem[][]>(() => [[
  {
    label: 'Светлая',
    icon: 'i-lucide-sun',
    type: 'checkbox',
    checked: colorMode.preference === 'light',
    onUpdateChecked: () => { colorMode.preference = 'light' },
  },
  {
    label: 'Тёмная',
    icon: 'i-lucide-moon',
    type: 'checkbox',
    checked: colorMode.preference === 'dark',
    onUpdateChecked: () => { colorMode.preference = 'dark' },
  },
  {
    label: 'Как в системе',
    icon: 'i-lucide-monitor',
    type: 'checkbox',
    checked: colorMode.preference === 'system',
    onUpdateChecked: () => { colorMode.preference = 'system' },
  },
]])
</script>

<template>
  <UDropdownMenu :items="items" :content="{ align: 'end' }">
    <UButton
      :icon="currentIcon"
      :label="showLabel ? currentLabel : undefined"
      color="neutral"
      variant="outline"
      size="sm"
      :aria-label="showLabel ? undefined : 'Переключить тему'"
      title="Тема оформления"
    />
  </UDropdownMenu>
</template>
