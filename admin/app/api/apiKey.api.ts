import type { ApiKeyCreate, ApiKeyCreateRep, ApiKeyMain, ApiKeyUpdate } from '~/types/apiKey'
import type { ListParams, PaginationInfo } from '~/types/common'

export const apiKeyApi = {
  list: (list_params: ListParams) => apiFetch<{ pagination_info: PaginationInfo, results: ApiKeyMain[] }>('/api-key', { query: { list_params: { ...list_params, sort: undefined } } }),
  create: (body: ApiKeyCreate) => apiFetch<ApiKeyCreateRep>('/api-key', { method: 'POST', body }),
  update: (id: string, body: ApiKeyUpdate) => apiFetch(`/api-key/${id}`, { method: 'PUT', body }),
  revoke: (id: string) => apiFetch(`/api-key/${id}/revoke`, { method: 'POST' }),
}
