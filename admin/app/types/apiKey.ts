export interface ApiKeyMain {
  id: string
  created_at: string
  modified_at: string
  name: string
  fingerprint: string
  last_used_at?: string | null
  revoked_at?: string | null
}

export interface ApiKeyCreate {
  name?: string
}

export interface ApiKeyCreateRep {
  id: string
  key: string
  fingerprint: string
}

export interface ApiKeyUpdate {
  name?: string
}
