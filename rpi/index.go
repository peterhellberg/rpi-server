package rpi

import "net/http"

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(indexHTML))
}

const indexHTML = `<!DOCTYPE html>
<html>
<head>
	<title>RPI-SERVER</title>
	<script src="https://unpkg.com/htmx.org@1.9.12"></script>
	<style>
		body { font-family: sans-serif; background: #111; color: #eee; margin: 2rem; }
		h1 { color: #7fd13b; }
		.grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(280px, 1fr)); gap: 1rem; }
		.card { background: #1c1c1c; border: 1px solid #333; border-radius: 8px; padding: 1rem; }
		.card h2 { margin-top: 0; font-size: 1.1rem; color: #7fd13b; }
		.val { font-size: 1.8rem; font-weight: bold; }
		.unit { font-size: 0.9rem; color: #999; }
		table { width: 100%; border-collapse: collapse; }
		td, th { padding: 0.25rem 0.5rem; text-align: left; border-bottom: 1px solid #333; }
		.muted { color: #888; font-size: 0.8rem; }
	</style>
</head>
<body>
	<h1>RPI-SERVER</h1>
	<div hx-get="/dashboard" hx-trigger="load, every 10s" hx-swap="innerHTML">
		<p class="muted">Loading&hellip;</p>
	</div>
</body>
</html>`
