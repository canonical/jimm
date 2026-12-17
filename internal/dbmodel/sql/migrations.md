# Notes

Migrations are applied using [golang-migrate](https://github.com/golang-migrate/migrate).
Previously migrations were applied using a home-grown solution and a `versions` table. 
The switch to golang-migrate was done to simplify our code.

To cater for existing deployments, we handle the case that the `versions` table still
exists and "force" the new migration tool to align with the old.

No "down" migrations are used currently. We aim to work with the philosophy that application
changes should be done such that we deprecate the use of any tables/columns, deploy these changes
and then later create a migration to make permanent changes to the DB. Ideally always moving
migrations forwards and never backwards.

By default, golang-migrate does not run migrations in a transactions.
**But**, the [postgres](https://github.com/golang-migrate/migrate/blob/master/database/postgres/README.md#multi-statement-mode) driver has slightly unique behavior - "running multiple SQL statements in one Exec executes them inside a transaction".
So each migration file is in fact run in a transaction when using PostgreSQL. To be more explicit, 
one can wrap the migration file with BEGIN/COMMIT instructions.

## Migration numbering

The `v3` and `v4` branches share one migration sequence. A database can be
upgraded from v3 to v4 and rolled back from v4 to v3, so both branches must
have every migration, with the same number and the same SQL.

- A new migration takes the next number, on either branch.
- Add it to both `v3` and `v4` in the same change, or before either is
  released.
- A migration must work with the code on both branches. If it removes or
  renames something one branch still uses, change that code on both branches
  too.
- Never renumber a released migration.

This is because golang-migrate records only the database's version. A
binary that has no migration file with that number fails to start with
`no migration found for version N`, and a binary only applies migrations
numbered above the recorded version.

### Migration 1001

JIMM v4.0.0 shipped `1001_unique_cloud_region_controller_priority`, from
when v4 migrations were numbered from 1000. It was renamed to `040` and
added to v3, so both branches share it. A database that ran v4.0.0 is
recorded at version 1001, and no later release has that file. Before
upgrading such a database, set its version to 40, as the schema is already
the same:

```sql
UPDATE jimm_schema_migrations SET version = 40, dirty = false;
```
