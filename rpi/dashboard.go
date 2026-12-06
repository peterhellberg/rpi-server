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
<div class="grid">
	<div class="card">
		<h2>Sense HAT</h2>
		<div><span class="val">%.1f</span> <span class="unit">&deg;C</span></div>
		<div><span class="val">%.1f</span> <span class="unit">%%RH</span></div>
		<div><span class="val">%.1f</span> <span class="unit">hPa</span></div>
		<p class="muted">Pressure sensor temp: %.1f &deg;C</p>
	</div>
	<div class="card">
		<h2>Tibber</h2>
		<div><span class="val">%.0f</span> <span class="unit">öre</span></div>
		<p class="muted">Energy: %.0f, Tax: %.0f</p>
	</div>
	<div class="card">
		<h2>Framebuffer</h2>
		<a href="%s"><img id="fb-img" src="%s" style="width:100%%;border-radius:4px;" alt="framebuffer"></a>
	</div>
	<div class="card">
		<h2>RuuviTags</h2>
		%s
	</div>
</div>
<p class="muted">Booted: %s &middot; Updated: %s</p>
<script>
	setInterval(function() {
		var img = document.getElementById('fb-img');
		var base = img.src.split('&t=')[0];
		img.src = base + '&t=' + Date.now();
	}, 2000);
</script>
`,
		data.SenseHat.Temperature,
		data.SenseHat.Humidity,
		data.SenseHat.Pressure,
		data.SenseHat.PressureTemperature,
		data.TibberCurrentPrice.Total,
		data.TibberCurrentPrice.Energy,
		data.TibberCurrentPrice.Tax,
		data.Framebuffer,
		data.Framebuffer,
		renderRuuviTags(data.RuuviTags),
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

func renderRuuviTags(tags RuuviTags) string {
	if len(tags.RAWv1) == 0 && len(tags.RAWv2) == 0 {
		return fmt.Sprintf(`<p class="muted">No tags seen in the last %s.</p>`, ruuviTTL)
	}

	var out strings.Builder

	for mac, t := range tags.RAWv2 {
		out.WriteString(fmt.Sprintf(`
<div class="card tag">
	<h2>%s</h2>
	<div><span class="val">%.1f</span> <span class="unit">&deg;C</span></div>
	<div><span class="val">%.1f</span> <span class="unit">%%RH</span></div>
	<div><span class="val">%.1f</span> <span class="unit">hPa</span></div>
	<p class="muted">%d mV &middot; %d moves &middot; seen %s</p>
</div>`,
			shortMAC(mac), t.Temperature, t.Humidity,
			float64(t.Pressure+50000)/100.0, t.Battery, t.Movement,
			t.Time.Format("15:04:05")))
	}

	for mac, t := range tags.RAWv1 {
		out.WriteString(fmt.Sprintf(`
<div class="card tag">
	<h2>%s</h2>
	<div><span class="val">%.1f</span> <span class="unit">&deg;C</span></div>
	<div><span class="val">%.1f</span> <span class="unit">%%RH</span></div>
	<p class="muted">seen %s</p>
</div>`,
			shortMAC(mac), t.Temperature, t.Humidity,
			t.Time.Format("15:04:05")))
	}

	return out.String()
}
