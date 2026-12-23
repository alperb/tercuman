-- Child tables reference their parent through a composite (organization_id, id)
-- foreign key, so a row can never point at another tenant's data, even through a bug.

CREATE FUNCTION tenant_organization_id() RETURNS uuid
LANGUAGE sql STABLE AS $$
    SELECT nullif(current_setting('tercuman.organization_id', true), '')::uuid
$$;

CREATE TABLE organizations (
    id         uuid PRIMARY KEY,
    slug       text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name       text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE projects (
    id              uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    slug            text NOT NULL CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name            text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    source_locale   text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organization_id, slug),
    UNIQUE (organization_id, id)
);

CREATE TABLE project_locales (
    organization_id uuid NOT NULL,
    project_id      uuid NOT NULL,
    locale          text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (project_id, locale),
    FOREIGN KEY (organization_id, project_id) REFERENCES projects (organization_id, id) ON DELETE CASCADE
);

CREATE TABLE keys (
    id              uuid PRIMARY KEY,
    organization_id uuid NOT NULL,
    project_id      uuid NOT NULL,
    namespace       text NOT NULL DEFAULT '',
    name            text NOT NULL CHECK (length(name) BETWEEN 1 AND 500),
    description     text NOT NULL DEFAULT '',
    maximum_length  integer CHECK (maximum_length > 0),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (project_id, namespace, name),
    UNIQUE (organization_id, id),
    FOREIGN KEY (organization_id, project_id) REFERENCES projects (organization_id, id) ON DELETE CASCADE
);

CREATE TABLE translations (
    id                  uuid PRIMARY KEY,
    organization_id     uuid NOT NULL,
    key_id              uuid NOT NULL,
    locale              text NOT NULL,
    status              text NOT NULL CHECK (status IN
                          ('missing', 'ai_draft', 'needs_review', 'approved', 'rejected', 'stale')),
    current_revision_id uuid,
    updated_at          timestamptz NOT NULL DEFAULT now(),
    UNIQUE (key_id, locale),
    UNIQUE (organization_id, id),
    FOREIGN KEY (organization_id, key_id) REFERENCES keys (organization_id, id) ON DELETE CASCADE
);

CREATE TABLE translation_revisions (
    id              uuid PRIMARY KEY,
    organization_id uuid NOT NULL,
    translation_id  uuid NOT NULL,
    value           text NOT NULL,
    provenance      text NOT NULL CHECK (provenance IN ('ai', 'human', 'translation_memory', 'import', 'machine_translation')),
    author          text,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organization_id, id),
    FOREIGN KEY (organization_id, translation_id) REFERENCES translations (organization_id, id) ON DELETE CASCADE
);

-- Deferred because a translation and its first revision are inserted in the same
-- transaction and each references the other.
ALTER TABLE translations
    ADD FOREIGN KEY (organization_id, current_revision_id) REFERENCES translation_revisions (organization_id, id)
    DEFERRABLE INITIALLY DEFERRED;

CREATE INDEX translation_revisions_translation_index ON translation_revisions (translation_id, created_at DESC);

-- FORCE makes the policies apply to the table owner too; the application role
-- owns these tables and must not be able to bypass them.
ALTER TABLE organizations ENABLE ROW LEVEL SECURITY;
ALTER TABLE organizations FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON organizations
    USING (id = tenant_organization_id()) WITH CHECK (id = tenant_organization_id());

DO $$
DECLARE table_name text;
BEGIN
    FOREACH table_name IN ARRAY ARRAY['projects', 'project_locales', 'keys', 'translations', 'translation_revisions'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', table_name);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', table_name);
        EXECUTE format('CREATE POLICY tenant_isolation ON %I USING (organization_id = tenant_organization_id()) WITH CHECK (organization_id = tenant_organization_id())', table_name);
    END LOOP;
END $$;
