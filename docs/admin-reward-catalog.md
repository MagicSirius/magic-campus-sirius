# Admin reward catalog and configurable reward sets

## Goal
Allow an administrator to compose reward sets from the game's existing item/entity catalog without modifying source game data or rebuilding the server.

## Data model
- `public.admin_reward_sets`: one configurable reward package/event/system slot. `system_key` identifies the owning subsystem (daily sign-in, online time, event, ranking, quest, PvE, gift code, etc.).
- `public.admin_reward_set_entries`: ordered entries in a set, with award type/id, quantity, probability, binding and quality metadata.
- Original catalog tables/views under `data` remain read-only. A reward entry references the original object by its type and ID; it does not copy or rename the source item.
- `source_status` distinguishes unverified data from rewards verified against the original client/data and custom administrator-created rewards. New sets default to disabled and unverified.

## Admin UI requirements
1. Search/browse the complete item catalog and supported reward entity types (items, equipment, pets, titles, buffs and skills where supported by the game protocol).
2. Show original ID, original name, icon, source type and whether source fidelity has been verified.
3. Compose a reward set by selecting catalog entries; edit quantity, probability, binding, quality and order.
4. Assign the set to a subsystem and configure optional start/end dates.
5. Preview and save as disabled first; require explicit activation.
6. Audit who changed a set and when; never mutate original catalog records.
7. Reject unsupported award types and invalid IDs/quantities at the API boundary.

## Important safety boundary
This migration provides persistent admin configuration only. It does not automatically connect every game subsystem to these configurations. Each subsystem must be integrated separately after its original protocol and reward semantics are verified. Do not mark values as original merely because they exist in a seed or demo panel.

## Security
RLS permits CRUD only when `public.is_admin()` returns true. Server routes must additionally require the dashboard admin session and use the service-role client only after session validation.
