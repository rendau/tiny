-- ключи доступа к /rest/* (заголовок X-Api-Key). Сам ключ в базе не хранится — только SHA-256
-- в hex (64 знака в нижнем регистре, как в api_keys.key у Shlink и в API_KEY_HASHES).
-- Отпечаток в админке и журнале — первые 8 знаков key_hash.
create table api_key (
    id           bigserial   primary key,
    created_at   timestamptz not null default now(),
    modified_at  timestamptz not null default now(),
    name         text        not null default '',
    key_hash     text        not null unique,
    last_used_at timestamptz,
    revoked_at   timestamptz
);
