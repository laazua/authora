# Migrations

Versioned SQL migrations live here.

Naming convention (golang-migrate style):
- `000001_description.up.sql`
- `000001_description.down.sql`

Migrations are the source of truth for schema changes. Do not rely on ORM auto-migration in production.
