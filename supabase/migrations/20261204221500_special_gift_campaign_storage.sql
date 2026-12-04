-- Durable special gift campaigns and per-character claim reservations.
create table if not exists player.special_gift_campaign (
    id bigint generated always as identity primary key,
    item_id integer not null check (item_id > 0),
    quantity integer not null check (quantity > 0),
    created_at timestamptz not null default now(),
    available_at timestamptz not null,
    expires_at timestamptz not null,
    check (expires_at > available_at)
);
create table if not exists player.special_gift_claim (
    campaign_id bigint not null references player.special_gift_campaign(id),
    character_id bigint not null check (character_id > 0),
    reserved_at timestamptz not null default now(),
    delivered_at timestamptz,
    primary key (campaign_id, character_id)
);
alter table player.special_gift_campaign enable row level security;
alter table player.special_gift_claim enable row level security;
revoke all on player.special_gift_campaign, player.special_gift_claim from public, anon, authenticated;
grant select, insert, update on player.special_gift_campaign, player.special_gift_claim to service_role;
grant usage, select on sequence player.special_gift_campaign_id_seq to service_role;
create policy special_gift_campaign_service on player.special_gift_campaign for all to service_role using (true) with check (true);
create policy special_gift_claim_service on player.special_gift_claim for all to service_role using (true) with check (true);
create index special_gift_campaign_window_idx on player.special_gift_campaign (available_at, expires_at);
