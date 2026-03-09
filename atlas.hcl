env "local" {
  src = "file://schema.sql"
  url = "postgres://postgres:postgres@localhost:5433/video_hub?sslmode=disable"
  dev = "docker://postgres/18"
  migration {
    dir = "file://migrations/atlas"
  }
}
