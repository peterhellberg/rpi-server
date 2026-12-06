package rpi

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	data := s.collectData(r.Context())

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `
<h2 class="section-title"><span class="icon">&#127774;</span> RuuviTags</h2>
<div class="grid tags-grid">
	%s
</div>

<div class="grid">
	<div class="card subtle">
		<h2><span class="icon">&#127777;</span> Sense HAT <span class="warn" title="Sensor sits directly on the RPi3 — reads several degrees high">&#9888;&#65039; unreliable</span></h2>
		<div class="stats">
			<div class="stat"><span class="label">Temperature</span><span class="stat-val %s">~%s<span class="unit">&deg;C</span></span></div>
			<div class="stat"><span class="label">Humidity</span><span class="stat-val">~%s<span class="unit">%%RH</span></span></div>
			<div class="stat"><span class="label">Pressure</span><span class="stat-val">%s<span class="unit">hPa</span></span></div>
		</div>
	</div>
	<div class="card subtle">
		<h2><span class="icon">&#9889;</span> Tibber</h2>
		<div class="stats">
			<div class="stat"><span class="label">Price</span><span class="stat-val">%s<span class="unit">&ouml;re</span></span></div>
			<div class="stat"><span class="label">Energy</span><span class="stat-sub">%s</span></div>
			<div class="stat"><span class="label">Tax</span><span class="stat-sub">%s</span></div>
		</div>
	</div>
	<div class="card subtle">
		<h2><span class="icon">&#128421;</span> Framebuffer</h2>
		<a href="%s" target="_blank"><img id="fb-img" src="%s" alt="framebuffer"></a>
	</div>
</div>
<p class="muted footer">Booted: %s &middot; Updated: %s</p>
<script>
(function() {
	if (window.__fbTimer) return;
	window.__fbLast = window.__fbLast || Date.now();

	function refresh() {
		var img = document.getElementById('fb-img');
		if (!img) return;
		var base = img.src.split('&t=')[0];
		var pre = new Image();
		pre.onload = function() {
			img.src = pre.src;
			window.__fbLast = Date.now();
		};
		pre.src = base + '&t=' + Date.now();
	}

	// first run right away so a fresh htmx swap doesn't linger on its initial src
	refresh();
	if (!window.__fbTimer) {
		window.__fbTimer = setInterval(refresh, 2000);
	}
})();
</script>
`,
		renderRuuviTags(data.RuuviTags),
		tempClass(data.SenseHat.Temperature),
		fmt.Sprintf("%.1f", data.SenseHat.Temperature),
		fmt.Sprintf("%.1f", data.SenseHat.Humidity),
		fmt.Sprintf("%.1f", data.SenseHat.Pressure),
		fmt.Sprintf("%.0f", data.TibberCurrentPrice.Total),
		fmt.Sprintf("%.0f", data.TibberCurrentPrice.Energy),
		fmt.Sprintf("%.0f", data.TibberCurrentPrice.Tax),
		data.Framebuffer,
		data.Framebuffer,
		data.Booted.Format(time.RFC1123),
		time.Now().Format("15:04:05"),
	)
}

func shortMAC(mac string) string {
	if len(mac) > 5 {
		return mac[len(mac)-5:] // "75:7f"
	}
	return mac
}

// tempClass colors the temperature value: blue when cold, red when hot.
func tempClass(t float64) string {
	switch {
	case t < 10:
		return "cold"
	case t > 28:
		return "hot"
	}
	return ""
}

// seenAgo renders a compact relative timestamp like "12s" or "3m".
func seenAgo(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	return fmt.Sprintf("%dh", int(d.Hours()))
}

// batteryIcon returns an emoji roughly matching the charge level.
func batteryIcon(mv uint16) string {
	switch {
	case mv < 2200:
		return "&#128336;"
	case mv < 2400:
		return "&#128338;"
	}
	return "&#128267;"
}

func renderRuuviTags(tags RuuviTags) string {
	if len(tags.RAWv1) == 0 && len(tags.RAWv2) == 0 {
		return fmt.Sprintf(`<p class="muted">No tags seen in the last %s.</p>`, ruuviTTL)
	}

	var out strings.Builder

	for mac, t := range tags.RAWv2 {
		out.WriteString(fmt.Sprintf(`
<div class="card tag">
	<h2><span class="icon">&#127774;</span> %s <span class="seen" title="%s">%s ago</span></h2>
	<div class="stats">
		<div class="stat"><span class="label">Temp</span><span class="stat-val %s">%.1f<span class="unit">&deg;C</span></span></div>
		<div class="stat"><span class="label">Hum</span><span class="stat-val">%.0f<span class="unit">%%</span></span></div>
		<div class="stat"><span class="label">hPa</span><span class="stat-val">%.0f</span></div>
	</div>
	<p class="muted">%s %d mV &middot; &#128099; %d moves</p>
</div>`,
			shortMAC(mac),
			t.Time.Format("15:04:05"), seenAgo(t.Time),
			tempClass(t.Temperature), t.Temperature,
			t.Humidity,
			float64(t.Pressure+50000)/100.0,
			batteryIcon(t.Battery), t.Battery, t.Movement,
		))
	}

	for mac, t := range tags.RAWv1 {
		out.WriteString(fmt.Sprintf(`
<div class="card tag">
	<h2><span class="icon">&#127774;</span> %s <span class="seen" title="%s">%s ago</span></h2>
	<div class="stats">
		<div class="stat"><span class="label">Temp</span><span class="stat-val %s">%.1f<span class="unit">&deg;C</span></span></div>
		<div class="stat"><span class="label">Hum</span><span class="stat-val">%.0f<span class="unit">%%</span></span></div>
	</div>
</div>`,
			shortMAC(mac),
			t.Time.Format("15:04:05"), seenAgo(t.Time),
			tempClass(t.Temperature), t.Temperature,
			t.Humidity,
		))
	}

	return out.String()
}
