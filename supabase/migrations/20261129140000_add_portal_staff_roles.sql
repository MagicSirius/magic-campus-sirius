-- Staff role foundation for the Sirius web portal.
-- Bootstrap the first ADM manually after deployment; public registration never grants roles.
CREATE TABLE IF NOT EXISTS public.account_staff_roles (
    account_id uuid PRIMARY KEY REFERENCES public.accounts(id) ON DELETE CASCADE,
    role text NOT NULL CHECK (role IN ('adm', 'staff')),
    permissions text[] NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (permissions <@ ARRAY[
        'players.read', 'players.ban', 'players.unban',
        'tickets.read', 'tickets.reply'
    ]::text[]),
    CHECK (role <> 'adm' OR cardinality(permissions) = 0)
);

CREATE TABLE IF NOT EXISTS public.staff_role_audit (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor_account_id uuid NOT NULL REFERENCES public.accounts(id),
    target_account_id uuid NOT NULL REFERENCES public.accounts(id),
    action text NOT NULL CHECK (action IN ('staff_granted', 'staff_updated', 'staff_removed')),
    old_role text,
    new_role text,
    old_permissions text[] NOT NULL DEFAULT '{}',
    new_permissions text[] NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE public.account_staff_roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.staff_role_audit ENABLE ROW LEVEL SECURITY;
REVOKE ALL ON public.account_staff_roles FROM anon, authenticated;
REVOKE ALL ON public.staff_role_audit FROM anon, authenticated;
GRANT SELECT, INSERT, UPDATE, DELETE ON public.account_staff_roles TO service_role;
GRANT SELECT, INSERT ON public.staff_role_audit TO service_role;
GRANT USAGE, SELECT ON SEQUENCE public.staff_role_audit_id_seq TO service_role;

COMMENT ON TABLE public.account_staff_roles IS
    'Server-validated portal roles. ADM is provisioned out-of-band and can manage Staff only.';
COMMENT ON TABLE public.staff_role_audit IS
    'Audit trail for Staff role and permission changes.';
