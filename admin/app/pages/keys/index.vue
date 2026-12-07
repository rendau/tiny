<script setup lang="ts">
import type { ApiKeyCreateRep, ApiKeyMain } from '~/types/apiKey'

// Ключи доступа к /rest/* (только администратор): выпуск со случайным значением (показывается
// один раз), подпись, просмотр времени (создан, использовался, отозван), необратимый отзыв.
const toast = useToast()
const { loading, run } = useApiAction()

const items = ref<ApiKeyMain[]>([])
const error = ref('')
const loaded = ref(false)

async function load() {
  error.value = ''
  try {
    items.value = (await apiKeyApi.list({ page: 0, page_size: 100 })).results ?? []
    loaded.value = true
  }
  catch (e) {
    error.value = apiErrorMessage(e)
  }
}
onMounted(load)

// Создание ключа (форма -> одноразовый показ выпущенного значения)
const createModal = ref(false)
const createName = ref('')
const created = ref<ApiKeyCreateRep | null>(null)
const copied = ref(false)

function openCreate() {
  createName.value = ''
  created.value = null
  copied.value = false
  createModal.value = true
}

function closeCreate() {
  createModal.value = false
}

watch(createModal, (open) => {
  if (!open) {
    created.value = null
    copied.value = false
  }
})

async function create() {
  const res = await run(
    () => apiKeyApi.create({ name: createName.value.trim() }),
    { success: 'Ключ создан' },
  )
  if (res) {
    created.value = res
    copied.value = false
    await load()
  }
}

// Значение ключа не попадает в текст уведомления — только факт копирования
async function copyCreatedKey() {
  if (!created.value)
    return
  try {
    await navigator.clipboard.writeText(created.value.key)
    copied.value = true
    toast.add({ title: 'Ключ скопирован', color: 'success' })
  }
  catch {
    toast.add({ title: 'Не удалось скопировать ключ', description: 'Выделите и скопируйте его вручную.', color: 'error' })
  }
}

function selectAll(event: FocusEvent) {
  const target = event.target as HTMLInputElement | null
  target?.select()
}

// Редактирование подписи
const editModal = ref(false)
const editing = ref<ApiKeyMain | null>(null)
const editName = ref('')

function openEdit(k: ApiKeyMain) {
  editing.value = k
  editName.value = k.name
  editModal.value = true
}

async function saveEdit() {
  const k = editing.value
  if (!k)
    return
  const ok = await run(async () => {
    await apiKeyApi.update(k.id, { name: editName.value.trim() })
    return true
  }, { success: 'Подпись сохранена' })
  if (ok) {
    editModal.value = false
    await load()
  }
}

// Необратимый отзыв
const revoking = ref<ApiKeyMain | null>(null)

async function revoke() {
  const k = revoking.value
  if (k && await run(() => apiKeyApi.revoke(k.id), { success: 'Ключ отозван' }) !== undefined) {
    revoking.value = null
    await load()
  }
}
</script>

<template>
  <UDashboardPanel id="keys">
    <template #header>
      <UDashboardNavbar title="Ключи">
        <template #leading>
          <UDashboardSidebarCollapse />
        </template>
        <template #right>
          <UButton icon="i-lucide-plus" label="Создать ключ" @click="openCreate" />
        </template>
      </UDashboardNavbar>
    </template>

    <template #body>
      <LoadAlert title="Не удалось загрузить ключи" :error="error" @retry="load" />

      <EmptyState
        v-if="loaded && items.length === 0"
        icon="i-lucide-key"
        title="Ключей доступа пока нет"
        description="Ключи нужны клиентам для запросов к /rest/* в заголовке X-Api-Key."
      >
        <UButton class="mt-2" icon="i-lucide-plus" label="Создать ключ" @click="openCreate" />
      </EmptyState>

      <div v-else-if="loaded" class="overflow-x-auto rounded-lg border border-default">
        <table class="w-full min-w-[760px] text-sm">
          <thead class="bg-elevated/50 text-left text-xs text-muted">
            <tr>
              <th class="px-4 py-2 font-medium">Подпись</th>
              <th class="px-4 py-2 font-medium" title="Первые 8 знаков SHA-256 — совпадает с полем key в журнале /rest/*">Отпечаток</th>
              <th class="px-4 py-2 font-medium">Статус</th>
              <th class="px-4 py-2 font-medium">Создан</th>
              <th class="px-4 py-2 font-medium">Использовался</th>
              <th class="px-4 py-2 font-medium">Отозван</th>
              <th class="px-4 py-2" />
            </tr>
          </thead>
          <tbody class="divide-y divide-default">
            <tr v-for="k in items" :key="k.id" :class="k.revoked_at ? 'opacity-60' : ''">
              <td class="px-4 py-2 text-highlighted">
                <span v-if="k.name">{{ k.name }}</span>
                <span v-else class="text-dimmed">Без подписи</span>
              </td>
              <td class="px-4 py-2 whitespace-nowrap">
                <span class="inline-flex items-center gap-1 font-mono text-xs" title="Первые 8 знаков SHA-256 — совпадает с полем key в журнале /rest/*">
                  {{ k.fingerprint }}
                  <CopyButton :text="k.fingerprint" />
                </span>
              </td>
              <td class="px-4 py-2 whitespace-nowrap">
                <UBadge :color="k.revoked_at ? 'neutral' : 'success'" variant="subtle" size="sm">
                  {{ k.revoked_at ? 'Отозван' : 'Активен' }}
                </UBadge>
              </td>
              <td class="px-4 py-2 whitespace-nowrap text-muted" :title="formatDateTimeFull(k.created_at)">
                {{ formatDateTime(k.created_at) }}
              </td>
              <td class="px-4 py-2 whitespace-nowrap text-muted" :title="k.last_used_at ? formatDateTimeFull(k.last_used_at) : 'По ключу ещё не было запросов'">
                {{ formatDateTime(k.last_used_at) }}
              </td>
              <td class="px-4 py-2 whitespace-nowrap text-muted" :title="formatDateTimeFull(k.revoked_at)">
                {{ formatDateTime(k.revoked_at) }}
              </td>
              <td class="px-4 py-2 text-right whitespace-nowrap">
                <UButton size="xs" color="neutral" variant="ghost" icon="i-lucide-pencil" aria-label="Изменить подпись" title="Изменить подпись" @click="openEdit(k)" />
                <UButton v-if="!k.revoked_at" size="xs" color="error" variant="ghost" icon="i-lucide-ban" aria-label="Отозвать" title="Отозвать" @click="revoking = k" />
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <UModal v-model:open="createModal" :title="created ? 'Ключ создан' : 'Создать ключ'" :dismissible="!created">
        <template #body>
          <div v-if="created" class="space-y-4">
            <UAlert
              color="warning"
              variant="subtle"
              icon="i-lucide-triangle-alert"
              title="Сохраните ключ сейчас"
              description="В базе хранится только хеш. После закрытия окна посмотреть значение ключа снова не получится."
            />
            <UFormField label="Ключ (X-Api-Key)" :hint="`Отпечаток: ${created.fingerprint}`">
              <UFieldGroup class="w-full">
                <UInput :model-value="created.key" readonly class="w-full font-mono" @focus="selectAll" />
                <UButton
                  :color="copied ? 'success' : 'neutral'"
                  variant="outline"
                  :icon="copied ? 'i-lucide-check' : 'i-lucide-copy'"
                  :label="copied ? 'Скопировано' : 'Скопировать'"
                  @click="copyCreatedKey"
                />
              </UFieldGroup>
            </UFormField>
          </div>
          <form v-else id="apikey-create-form" class="space-y-4" @submit.prevent="create">
            <UFormField label="Подпись" description="Кому выдан ключ; можно задать или изменить позже">
              <UInput v-model="createName" placeholder="Например: сайт, мобильное приложение" class="w-full" autofocus />
            </UFormField>
          </form>
        </template>
        <template #footer>
          <div class="flex w-full justify-end gap-2">
            <template v-if="created">
              <UButton label="Готово" @click="closeCreate" />
            </template>
            <template v-else>
              <UButton color="neutral" variant="ghost" label="Отмена" @click="closeCreate" />
              <UButton type="submit" form="apikey-create-form" label="Создать" :loading="loading" />
            </template>
          </div>
        </template>
      </UModal>

      <UModal v-model:open="editModal" title="Подпись ключа">
        <template #body>
          <form id="apikey-edit-form" class="space-y-4" @submit.prevent="saveEdit">
            <UFormField label="Подпись" :hint="editing ? `Отпечаток: ${editing.fingerprint}` : undefined">
              <UInput v-model="editName" placeholder="Например: сайт, мобильное приложение" class="w-full" autofocus />
            </UFormField>
          </form>
        </template>
        <template #footer>
          <div class="flex w-full justify-end gap-2">
            <UButton color="neutral" variant="ghost" label="Отмена" @click="editModal = false" />
            <UButton type="submit" form="apikey-edit-form" label="Сохранить" :loading="loading" />
          </div>
        </template>
      </UModal>

      <ConfirmModal
        :open="!!revoking"
        title="Отозвать ключ?"
        :description="revoking ? `Ключ «${revoking.name || revoking.fingerprint}» (${revoking.fingerprint}) сразу перестанет работать для /rest/*. Вернуть его нельзя — для нового доступа понадобится создать другой ключ.` : undefined"
        confirm-label="Отозвать"
        :loading="loading"
        @update:open="v => { if (!v) revoking = null }"
        @confirm="revoke"
      />
    </template>
  </UDashboardPanel>
</template>
