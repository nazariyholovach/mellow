env "local" {
  url = getenv("ATLAS_DATABASE_URL")

  dev = "docker://mysql/8.4/dev"

  schema {
    src = "file://apps/api/db/schema.sql"
  }

  migration {
    dir = "file://apps/api/db/migrations"
  }
}