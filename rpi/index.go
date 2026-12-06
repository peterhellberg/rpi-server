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
		.card h2 {
			display: flex;
			align-items: center;
			gap: 0.4rem;
			font-size: 0.95rem;
			text-transform: uppercase;
			letter-spacing: 0.05em;
			color: var(--muted, #888);
			margin-bottom: 0.75rem;
		}
		.icon { font-size: 1.1rem; }
		.stats {
			display: flex;
			flex-direction: column;
			gap: 0.35rem;
		}
		.stat {
			display: flex;
			justify-content: space-between;
			align-items: baseline;
		}
		.stat .label { font-size: 0.8rem; color: var(--muted, #888); }
		.stat-val { font-size: 1.35rem; font-weight: 600; font-variant-numeric: tabular-nums; }
		.stat-sub { font-size: 1rem; color: var(--muted, #888); }
		.unit { font-size: 0.75em; font-weight: 400; margin-left: 0.2rem; color: var(--muted, #888); }
		.stat-val.cold { color: #3b82f6; }
		.stat-val.hot  { color: #ef4444; }
		.seen {
			margin-left: auto;
			font-size: 0.7rem;
			font-weight: 400;
			text-transform: none;
			letter-spacing: 0;
			color: var(--muted, #888);
			background: rgba(128,128,128,0.12);
			padding: 0.1rem 0.45rem;
			border-radius: 999px;
		}
		.section-title {
			margin: 1.25rem 0 0.75rem;
			display: flex;
			align-items: center;
			gap: 0.4rem;
			font-size: 0.95rem;
			text-transform: uppercase;
			letter-spacing: 0.05em;
			color: var(--muted, #888);
		}
		.footer { margin-top: 1.25rem; text-align: center; }
		.tags-grid { grid-template-columns: repeat(auto-fill, minmax(180px, 1fr)); }
    .subtle {
    	opacity: 0.75;
    }
    .subtle:hover {
    	opacity: 1;
    }
    .subtle .stat-val {
    	font-size: 1.05rem;   /* smaller numbers than the Ruuvi cards */
    	font-weight: 500;
    }
    .warn {
    	margin-left: auto;
    	font-size: 0.7rem;
    	font-weight: 400;
    	text-transform: none;
    	letter-spacing: 0;
    	color: #b45309;
    	background: rgba(245, 158, 11, 0.15);
    	padding: 0.1rem 0.45rem;
    	border-radius: 999px;
    }
  </style>
</head>
<body>
	<h1>RPI-SERVER</h1>
	<div hx-get="/dashboard" hx-trigger="load, every 10s" hx-swap="innerHTML">
		<p class="muted">Loading&hellip;</p>
	</div>
</body>
</html>`
