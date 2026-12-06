package scan

import (
	"path/filepath"
	"strings"
)

type rule struct {
	match []string // all must appear in "name cmdline" (lowercased)
	kind  string
	group Group
}

// rules are checked in order; the first match wins.
var rules = []rule{
	// frameworks and dev servers
	{[]string{"next-server"}, "Next.js", Project},
	{[]string{"next dev"}, "Next.js", Project},
	{[]string{"next start"}, "Next.js", Project},
	{[]string{".bin/next"}, "Next.js", Project},
	{[]string{"vite"}, "Vite", Project},
	{[]string{"astro"}, "Astro", Project},
	{[]string{"nuxt"}, "Nuxt", Project},
	{[]string{"remix"}, "Remix", Project},
	{[]string{"svelte-kit"}, "SvelteKit", Project},
	{[]string{"storybook"}, "Storybook", Project},
	{[]string{"webpack"}, "webpack", Project},
	{[]string{"parcel"}, "Parcel", Project},
	{[]string{"wrangler"}, "Wrangler", Project},
	{[]string{"expo start"}, "Expo", Project},
	{[]string{"manage.py", "runserver"}, "Django", Project},
	{[]string{"uvicorn"}, "Uvicorn", Project},
	{[]string{"gunicorn"}, "Gunicorn", Project},
	{[]string{"flask"}, "Flask", Project},
	{[]string{"fastapi"}, "FastAPI", Project},
	{[]string{"jupyter"}, "Jupyter", Project},
	{[]string{"http.server"}, "python http.server", Project},
	{[]string{"rails"}, "Rails", Project},
	{[]string{"puma"}, "Puma", Project},
	{[]string{"hugo"}, "Hugo", Project},
	{[]string{"jekyll"}, "Jekyll", Project},
	{[]string{"go-build"}, "go run", Project},
	// databases and services
	{[]string{"postgres"}, "PostgreSQL", Service},
	{[]string{"mysqld"}, "MySQL", Service},
	{[]string{"mariadbd"}, "MariaDB", Service},
	{[]string{"redis-server"}, "Redis", Service},
	{[]string{"valkey"}, "Valkey", Service},
	{[]string{"mongod"}, "MongoDB", Service},
	{[]string{"memcached"}, "Memcached", Service},
	{[]string{"clickhouse"}, "ClickHouse", Service},
	{[]string{"elasticsearch"}, "Elasticsearch", Service},
	{[]string{"rabbitmq"}, "RabbitMQ", Service},
	{[]string{"nats-server"}, "NATS", Service},
	{[]string{"ollama"}, "Ollama", Service},
	{[]string{"com.docker"}, "Docker", Service},
	{[]string{"docker"}, "Docker", Service},
	{[]string{"orbstack"}, "OrbStack", Service},
	{[]string{"colima"}, "Colima", Service},
	{[]string{"nginx"}, "nginx", Service},
	{[]string{"caddy"}, "Caddy", Service},
	{[]string{"tailscale"}, "Tailscale", Service},
	// macOS regulars people wonder about
	{[]string{"controlce"}, "AirPlay Receiver", System},
	{[]string{"rapportd"}, "Handoff (rapportd)", System},
	{[]string{"sharingd"}, "AirDrop (sharingd)", System},
	{[]string{"cupsd"}, "Printing (cups)", System},
}

// runtimes: a generic process in a project folder is still "your project".
var runtimes = map[string]string{"node": "Node", "bun": "Bun", "deno": "Deno", "python": "Python", "python3": "Python",
	"ruby": "Ruby", "java": "Java", "php": "PHP", "dotnet": ".NET", "beam.smp": "Elixir"}

func classify(name, cmdline, exe string) (string, Group) {
	hay := strings.ToLower(name + " " + cmdline)
	for _, r := range rules {
		ok := true
		for _, m := range r.match {
			if !strings.Contains(hay, m) {
				ok = false
				break
			}
		}
		if ok {
			return r.kind, r.group
		}
	}
	base := strings.ToLower(filepath.Base(exe))
	if base == "" || base == "." {
		base = strings.ToLower(name)
	}
	if k, ok := runtimes[base]; ok {
		return k, Project
	}
	if k, ok := runtimes[strings.ToLower(name)]; ok {
		return k, Project
	}
	// apps from /Applications or the OS
	if strings.Contains(exe, ".app/") || strings.HasPrefix(exe, "/System/") || strings.HasPrefix(exe, "/usr/libexec/") || strings.HasPrefix(exe, "/usr/sbin/") {
		return "", System
	}
	return "", Project
}
