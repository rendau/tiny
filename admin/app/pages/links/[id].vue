<script setup lang="ts">
import type { LinkMain } from '~/types/link'
import type { LinkFormErrors } from '~/utils/link'

// Карточка ссылки: правка всего, кроме кода и домена, и удаление
const route = useRoute()
const toast = useToast()
const backTo = useLinksBack()
const { loading: removing, run } = useApiAction()
const { tags, load: loadTags } = useTags()

const id = computed(() => String(route.params.id))

const link = ref<LinkMain | null>(null)
const form = ref(emptyLinkForm())
// что лежит на сервере — чтобы понять, есть ли несохранённые правки
const savedSnapshot = ref('')
const loadError = ref('')
const notFound = ref(false)

const submitted = ref(false)
const saving = ref(false)
const error = ref('')
// ошибки по полям, которые вернул сервер; пропадают, как только форму начали править
const serverErrors = ref<LinkFormErrors>({})

function applyLink(l: LinkMain) {
  link.value = l
  form.value = linkToForm(l)
  savedSnapshot.value = JSON.stringify(formToUpdate(form.value))
  submitted.value = false
}

async function load() {
  loadError.value = ''
  notFound.value = false
  try {
    applyLink(await linkApi.get(id.value))
  }
  catch (e) {
    if (apiErrorCode(e) === 'object_not_found')
      notFound.value = true
    else
      loadError.value = apiErrorMessage(e)
  }
}
onMounted(() => {
  void load()
  void loadTags()
})

const localErrors = computed(() => validateLinkForm(form.value, 'edit'))
const errors = computed<LinkFormErrors>(() => ({ ...serverErrors.value, ...(submitted.value ? localErrors.value : {}) }))
const changed = computed(() => !!link.value && JSON.stringify(formToUpdate(form.value)) !== savedSnapshot.value)

watch(form, () => {
  serverErrors.value = {}
  error.value = ''
}, { deep: true })

async function save() {
  submitted.value = true
  if (Object.keys(localErrors.value).length)
    return
  saving.value = true
  error.value = ''
  try {
    await linkApi.update(id.value, formToUpdate(form.value))
    toast.add({ title: 'Сохранено', color: 'success' })
    // показать то, что сервер сохранил на самом деле
    applyLink(await linkApi.get(id.value))
    void loadTags()
  }
  catch (e) {
    serverErrors.value = apiErrorFields(e)
    error.value = apiErrorMessage(e)
  }
  finally {
    saving.value = false
  }
}

const confirmOpen = ref(false)
async function remove() {
  if (await run(() => linkApi.remove(id.value), { success: 'Ссылка удалена' }) !== undefined) {
    confirmOpen.value = false
    await navigateTo(backTo.value)
  }
}

const state = computed(() => link.value ? linkState(link.value) : 'active')
</script>

<template>
  <div class="mx-auto w-full max-w-2xl space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex min-w-0 items-center gap-3">
        <UButton
          icon="i-lucide-arrow-left"
          color="neutral"
          variant="outline"
          size="sm"
          aria-label="Назад к списку"
          title="Назад к списку"
          :to="backTo"
        />
        <h1 class="truncate text-xl font-semibold tracking-tight text-highlighted" :class="link ? 'font-mono text-lg' : ''">
          <template v-if="link">
            <span class="font-normal text-dimmed">{{ shortUrlParts(link.short_url).prefix }}</span>{{ shortUrlParts(link.short_url).code }}
          </template>
          <template v-else>Ссылка</template>
        </h1>
      </div>
      <UButton v-if="link" color="error" variant="soft" size="sm" icon="i-lucide-trash-2" label="Удалить" @click="confirmOpen = true" />
    </div>

    <LoadAlert title="Не удалось загрузить ссылку" :error="loadError" @retry="load" />

    <EmptyState
      v-if="notFound"
      icon="i-lucide-link-2-off"
      title="Такой ссылки нет"
      description="Возможно, её удалили."
    >
      <UButton color="neutral" variant="outline" label="К списку" :to="backTo" />
    </EmptyState>

    <template v-if="link">
      <div class="space-y-3 rounded-xl border border-default bg-elevated/70 p-4 sm:p-5">
        <div class="flex flex-wrap items-center gap-2">
          <a
            :href="link.short_url"
            target="_blank"
            rel="noopener noreferrer"
            class="min-w-0 flex-1 font-mono text-base font-semibold break-all text-(--app-primary-text) hover:underline"
          >{{ link.short_url }}</a>
          <UBadge v-if="state === 'expired'" color="error" variant="subtle" class="rounded-full">
            <span class="size-1.5 rounded-full bg-error" aria-hidden="true" />
            истекла
          </UBadge>
          <UBadge v-else-if="state === 'pending'" color="warning" variant="subtle" class="rounded-full">
            <span class="size-1.5 rounded-full bg-warning" aria-hidden="true" />
            ещё не началась
          </UBadge>
          <CopyButton :text="link.short_url" label="Скопировать" />
        </div>
        <dl class="grid grid-cols-2 gap-x-4 gap-y-2 border-t border-default pt-3 text-xs sm:grid-cols-4">
          <div>
            <dt class="text-dimmed">Код</dt>
            <dd class="mt-0.5 truncate font-mono font-medium text-highlighted" :title="link.short_code">{{ link.short_code }}</dd>
          </div>
          <div>
            <dt class="text-dimmed">Домен</dt>
            <dd class="mt-0.5 truncate text-highlighted" :title="link.domain || 'основной (любой наш домен)'">{{ link.domain || 'основной' }}</dd>
          </div>
          <div>
            <dt class="text-dimmed">Создана</dt>
            <dd class="mt-0.5 text-default tabular-nums" :title="formatDateTimeFull(link.created_at)">{{ formatDateTime(link.created_at) }}</dd>
          </div>
          <div>
            <dt class="text-dimmed">Изменена</dt>
            <dd class="mt-0.5 text-default tabular-nums" :title="formatDateTimeFull(link.modified_at)">{{ formatDateTime(link.modified_at) }}</dd>
          </div>
        </dl>
        <p class="text-xs text-dimmed">Код и домен изменить нельзя. Нужен другой — создайте новую ссылку.</p>
      </div>

      <form class="app-surface space-y-5 rounded-xl p-5 sm:p-6" novalidate @submit.prevent="save">
        <LinkForm v-model="form" mode="edit" :errors="errors" :tag-suggestions="tags" />
        <UAlert v-if="error" color="error" variant="subtle" title="Не сохранено" :description="error" />
        <div class="flex flex-wrap items-center justify-end gap-2 border-t border-default pt-4">
          <span v-if="changed" class="me-auto text-xs text-muted">Есть несохранённые изменения</span>
          <UButton color="neutral" variant="ghost" label="К списку" :to="backTo" />
          <UButton type="submit" icon="i-lucide-check" label="Сохранить" :loading="saving" :disabled="!changed" />
        </div>
      </form>
    </template>

    <ConfirmModal
      v-model:open="confirmOpen"
      title="Удалить ссылку?"
      :description="link ? `${shortUrlLabel(link.short_url)} перестанет открываться. Вернуть её будет нельзя.` : undefined"
      :loading="removing"
      @confirm="remove"
    />
  </div>
</template>
