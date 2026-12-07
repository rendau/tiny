<script setup lang="ts">
// Копировать текст в буфер обмена. С подписью — обычная кнопка, без подписи — значок.
const props = defineProps<{
  text: string
  label?: string
}>()
const toast = useToast()
const copied = ref(false)
let resetTimer: ReturnType<typeof setTimeout> | undefined

async function copy() {
  try {
    await navigator.clipboard.writeText(props.text)
    copied.value = true
    clearTimeout(resetTimer)
    resetTimer = setTimeout(() => { copied.value = false }, 1400)
    toast.add({ title: 'Скопировано', description: props.text, color: 'success' })
  }
  catch {
    toast.add({ title: 'Не удалось скопировать', color: 'error' })
  }
}

onBeforeUnmount(() => clearTimeout(resetTimer))
</script>

<template>
  <UButton
    :icon="copied ? 'i-lucide-check' : 'i-lucide-copy'"
    :size="label ? 'md' : 'xs'"
    :color="copied ? 'success' : 'neutral'"
    :variant="label ? 'outline' : 'ghost'"
    :label="label ? (copied ? 'Скопировано' : label) : undefined"
    :aria-label="label ? undefined : 'Скопировать'"
    :title="label ? undefined : 'Скопировать'"
    @click="copy"
  />
</template>
