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
    /* Page fits the viewport — no vertical scroll on a typical screen */
    body {
    	font-family: sans-serif;
    	background: #111;
    	color: #eee;
    	margin: 0;
    	padding: 0.75rem 1rem;
    	min-height: 100vh;
    	box-sizing: border-box;
    	overflow-x: hidden;
    }
    h1 { color: #7fd13b; margin: 0 0 0.75rem; font-size: 1.3rem; }
    
    /* Main grid: Sense HAT / Tibber / Framebuffer in one row */
    .grid {
    	display: grid;
    	grid-template-columns: repeat(3, 1fr);
    	gap: 0.75rem;
    	align-items: start;
    }
    
    /* Compact cards */
    .card { background: #1c1c1c; border: 1px solid #333; border-radius: 8px; padding: 0.6rem 0.8rem; }
    .card h2 {
    	display: flex;
    	align-items: center;
    	gap: 0.4rem;
    	margin: 0 0 0.4rem;
    	font-size: 0.8rem;
    	text-transform: uppercase;
    	letter-spacing: 0.05em;
    	color: #888;
    }
    .icon { font-size: 1.1rem; }
    
    /* Stat rows: label left, value right */
    .stats { display: flex; flex-direction: column; gap: 0.15rem; }
    .stat { display: flex; justify-content: space-between; align-items: baseline; }
    .stat .label { font-size: 0.8rem; color: #888; }
    .stat-val {
    	font-size: 1.05rem;
    	font-weight: 600;
    	font-variant-numeric: tabular-nums;
    }
    .stat-sub { font-size: 0.9rem; color: #888; }
    .unit { font-size: 0.75em; font-weight: 400; margin-left: 0.2rem; color: #888; }
    .stat-val.cold { color: #3b82f6; }
    .stat-val.hot  { color: #ef4444; }
    
    .muted { color: #888; font-size: 0.75rem; margin: 0.2rem 0 0; }
    
    /* Demoted (unreliable) cards */
    .subtle { opacity: 0.75; }
    .subtle:hover { opacity: 1; }
    
    /* "unreliable" warning pill on the Sense HAT card */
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
    
    /* "seen x ago" pill on Ruuvi tag cards */
    .seen {
    	margin-left: auto;
    	font-size: 0.7rem;
    	font-weight: 400;
    	text-transform: none;
    	letter-spacing: 0;
    	color: #888;
    	background: rgba(128,128,128,0.12);
    	padding: 0.1rem 0.45rem;
    	border-radius: 999px;
    }
    
    /* Ruuvi tags: own section, auto-fill small cards, gap between them */
    .section-title {
    	margin: 0 0 0.5rem;
    	display: flex;
    	align-items: center;
    	gap: 0.4rem;
    	font-size: 0.8rem;
    	text-transform: uppercase;
    	letter-spacing: 0.05em;
    	color: #888;
    }
    .tags-grid {
    	grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
    	gap: 0.5rem;
    	margin-bottom: 0.75rem;
    }
    .tag { padding: 0.5rem 0.65rem; }
    .tag .stat-val { font-size: 1rem; }
    .tag .muted { font-size: 0.7rem; }
    
    /* Framebuffer image: fully visible, scaled down to fit the box */
    #fb { min-height: 140px; }
    #fb-img {
      height: 140px;
      width: 100%;
      object-fit: contain;
      image-rendering: pixelated;
      background: #0a0a0a;
      border-radius: 6px;
      border: 1px solid #333;
      display: block;
    }
    
    .footer { margin-top: 0.5rem; text-align: center; font-size: 0.75rem; }
	</style>
</head>
<body>
	<h1>RPI-SERVER</h1>
	<div hx-get="/dashboard" hx-trigger="load, every 10s" hx-swap="innerHTML">
		<p class="muted">Loading&hellip;</p>
	</div>
</body>
</html>`
