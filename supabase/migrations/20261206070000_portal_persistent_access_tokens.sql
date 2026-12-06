-- Store only a one-way digest for each account's persistent portal game link.
-- Existing accounts remain untouched until the player explicitly creates a link.
ALTER TABLE public.accounts
    ADD COLUMN IF NOT EXISTS portal_access_token_hash text;

CREATE UNIQUE INDEX IF NOT EXISTS accounts_portal_access_token_hash_uidx
    ON public.accounts (portal_access_token_hash)
    WHERE portal_access_token_hash IS NOT NULL;

COMMENT ON COLUMN public.accounts.portal_access_token_hash IS
    'SHA-256 digest of the player-managed persistent portal access token; plaintext is shown only when generated.';
