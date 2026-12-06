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
		<div><span class="val">%.0f</span> <span class="unit">&oslash;re</span></div>
		<p class="muted">Energy: %.0f, Tax: %.0f</p>
	</div>
	<div class="card">
		<h2>Framebuffer</h2>
		<a href="%s"><img src="%s" style="width:100%%;border-radius:4px;" alt="framebuffer"></a>
	</div>
	<div class="card">
		<h2>RuuviTags</h2>
		%s
	</div>
</div>
<p class="muted">Booted: %s &middot; Updated: %s</p>
`,
		data.SenseHat.Temperature,
		data.SenseHat.Humidity,
		data.SenseHat.Pressure,
		data.SenseHat.PressureTemperature,
		data.TibberCurrentPrice.Total, data.TibberCurrentPrice.Energy, data.TibberCurrentPrice.Tax,
		data.Framebuffer, data.Framebuffer,
		renderRuuviTags(data.RuuviTags),
		data.Booted.Format(time.RFC1123),
		time.Now().Format("15:04:05"),
	)
}

func renderRuuviTags(tags RuuviTags) string {
	if len(tags.RAWv1) == 0 && len(tags.RAWv2) == 0 {
		return `<p class="muted">No tags seen in the last %s.</p>`
	}

	var out strings.Builder

	out.WriteString(`<table><tr><th>MAC</th><th>Temp</th><th>Hum</th><th>hPa</th><th>Batt</th><th>Moves</th><th>Seen</th></tr>`)

	for mac, t := range tags.RAWv2 {
		out.WriteString(fmt.Sprintf(`<tr><td>%s</td><td>%.2f &deg;C</td><td>%.1f %%</td><td>%.1f</td><td>%d mV</td><td>%d</td><td>%s</td></tr>`,
			mac, t.Temperature, t.Humidity, float64(t.Pressure+50000)/100.0, t.Battery, t.Movement,
			t.Time.Format("15:04:05")))
	}

	for mac, t := range tags.RAWv1 {
		out.WriteString(fmt.Sprintf(`<tr><td>%s</td><td>%.2f &deg;C</td><td>%.1f %%</td><td>%.1f</td><td>&ndash;</td><td>&ndash;</td><td>%s</td></tr>`,
			mac, t.Temperature, t.Humidity, float64(t.Pressure)/100.0,
			t.Time.Format("15:04:05")))
	}

	return out.String() + `</table>`
}
