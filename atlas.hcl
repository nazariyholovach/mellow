env "local" {
  url = getenv("ATLAS_DATABASE_URL")

  dev = "docker://postgres/18/dev?search_path=public"

  schema {
    src = "file://apps/api/sql/schema.sql"
  }

  migration {
    dir = "file://apps/api/sql/migrations"
  }
}
