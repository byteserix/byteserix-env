package dockercheck

import "testing"

func TestParseComposeFile(t *testing.T) {
	raw := `
services:
  postgres:
    image: postgres:16-alpine # db
    ports:
      - "5432:5432"
    healthcheck:
      test: ["CMD-SHELL", "pg_isready"]
  api:
    build: ./api
    ports:
      - "127.0.0.1:8080:8080/tcp"
    env_file:
      - .env.local
      - path: .env.secret
    depends_on:
      - postgres
volumes:
  pgdata:
`
	svcs := ParseComposeFile(raw)
	if len(svcs) != 2 {
		t.Fatalf("expected 2 services, got %d (%+v)", len(svcs), svcs)
	}

	pg := svcs[0]
	if pg.Name != "postgres" || pg.Image != "postgres:16-alpine" || !pg.HasHealthcheck {
		t.Fatalf("unexpected postgres service: %+v", pg)
	}
	if len(pg.Ports) != 1 || pg.Ports[0].HostPort != 5432 || pg.Ports[0].ContainerPort != 5432 {
		t.Fatalf("unexpected postgres ports: %+v", pg.Ports)
	}

	api := svcs[1]
	if api.Name != "api" || api.Build != "./api" || api.HasHealthcheck {
		t.Fatalf("unexpected api service: %+v", api)
	}
	if len(api.Ports) != 1 || api.Ports[0].HostPort != 8080 || api.Ports[0].Protocol != "tcp" {
		t.Fatalf("unexpected api ports: %+v", api.Ports)
	}
	if len(api.EnvFiles) != 2 || api.EnvFiles[0] != ".env.local" || api.EnvFiles[1] != ".env.secret" {
		t.Fatalf("unexpected api env_files: %+v", api.EnvFiles)
	}
	if len(api.DependsOn) != 1 || api.DependsOn[0] != "postgres" {
		t.Fatalf("unexpected api depends_on: %+v", api.DependsOn)
	}
}
