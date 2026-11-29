-- Configurable reward sets for the GM dashboard.
-- Original game data remains read-only; administrators edit only these overlays.
create table if not exists public.admin_reward_sets (
    id bigint generated always as identity primary key,
    system_key text not null,
    name text not null,
    description text not null default '',
    enabled boolean not null default false,
    starts_at timestamptz,
    ends_at timestamptz,
    source_status text not null default 'unverified'
        check (source_status in ('unverified', 'verified_original', 'custom')),
    source_notes text not null default '',
    config jsonb not null default '{}'::jsonb,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    constraint admin_reward_sets_dates_check
        check (ends_at is null or starts_at is null or ends_at > starts_at)
);
create index if not exists admin_reward_sets_system_idx
    on public.admin_reward_sets (system_key, enabled);
create table if not exists public.admin_reward_set_entries (
    id bigint generated always as identity primary key,
    reward_set_id bigint not null references public.admin_reward_sets(id) on delete cascade,
    sort_order integer not null default 0,
    award_type integer not null default 29,
    award_id bigint not null,
    quantity bigint not null default 1 check (quantity > 0),
    probability numeric(8,4) not null default 100 check (probability >= 0 and probability <= 100),
    bound boolean not null default false,
    quality integer not null default 0 check (quality >= 0),
    extra jsonb not null default '{}'::jsonb,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);
create index if not exists admin_reward_entries_set_idx
    on public.admin_reward_set_entries (reward_set_id, sort_order, id);
alter table public.admin_reward_sets enable row level security;
alter table public.admin_reward_set_entries enable row level security;
drop policy if exists "admin manages reward sets" on public.admin_reward_sets;
create policy "admin manages reward sets" on public.admin_reward_sets
    for all to authenticated using (public.is_admin()) with check (public.is_admin());
drop policy if exists "admin manages reward set entries" on public.admin_reward_set_entries;
create policy "admin manages reward set entries" on public.admin_reward_set_entries
    for all to authenticated using (public.is_admin()) with check (public.is_admin());
grant select, insert, update, delete on public.admin_reward_sets to authenticated;
grant select, insert, update, delete on public.admin_reward_set_entries to authenticated;
grant usage, select on sequence public.admin_reward_sets_id_seq to authenticated;
grant usage, select on sequence public.admin_reward_set_entries_id_seq to authenticated;
