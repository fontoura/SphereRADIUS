package cli

import (
	"fmt"
	"io"
	"text/tabwriter"
	"time"
)

// WriteStatus renders the system summary and per-radlet table to w in a
// human-friendly, scannable layout.
func WriteStatus(w io.Writer, status Status) error {
	s := status.System
	if _, err := fmt.Fprintf(w,
		"System: %d radlets, %d healthy, %d stale | requests=%d accepts=%d rejects=%d\n\n",
		s.TotalRadlets, s.HealthyRadlets, s.StaleRadlets, s.RequestsTotal, s.AcceptsTotal, s.RejectsTotal,
	); err != nil {
		return err
	}

	if len(status.Radlets) == 0 {
		_, err := fmt.Fprintln(w, "No radlets registered.")
		return err
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, "RADLET ID\tHEALTHY\tLAST SEEN\tUPTIME\tREQUESTS\tACCEPTS\tREJECTS"); err != nil {
		return err
	}
	for _, r := range status.Radlets {
		if _, err := fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%d\t%d\t%d\n",
			r.ID,
			healthyLabel(r),
			formatLastSeen(r.LastSeenAt),
			formatUptime(r.UptimeSeconds),
			r.RequestsTotal,
			r.AcceptsTotal,
			r.RejectsTotal,
		); err != nil {
			return err
		}
	}
	return tw.Flush()
}

func healthyLabel(r Radlet) string {
	switch {
	case r.Stale:
		return "stale"
	case r.Healthy:
		return "yes"
	default:
		return "no"
	}
}

func formatUptime(seconds int64) string {
	if seconds <= 0 {
		return "0s"
	}
	d := time.Duration(seconds) * time.Second
	switch {
	case d >= 24*time.Hour:
		return fmt.Sprintf("%dd%dh", seconds/86400, (seconds%86400)/3600)
	case d >= time.Hour:
		return fmt.Sprintf("%dh%dm", seconds/3600, (seconds%3600)/60)
	case d >= time.Minute:
		return fmt.Sprintf("%dm%ds", seconds/60, seconds%60)
	default:
		return fmt.Sprintf("%ds", seconds)
	}
}

func formatLastSeen(raw string) string {
	if raw == "" {
		return "never"
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return raw
	}
	elapsed := time.Since(t)
	if elapsed < 0 {
		elapsed = 0
	}
	switch {
	case elapsed < time.Minute:
		return fmt.Sprintf("%ds ago", int(elapsed.Seconds()))
	case elapsed < time.Hour:
		return fmt.Sprintf("%dm ago", int(elapsed.Minutes()))
	default:
		return fmt.Sprintf("%dh ago", int(elapsed.Hours()))
	}
}
