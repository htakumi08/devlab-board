package bootstrap

import "log/slog"

// Framework errors can contain SQL diagnostics, URLs, credentials or input.
func safeLogAttribute(_ []string, a slog.Attr) slog.Attr {
	switch a.Key {
	case slog.TimeKey, slog.LevelKey, "type", "location", "status":
		return a
	case slog.MessageKey:
		return slog.String(a.Key, "Laravel request or service error")
	default:
		return slog.Attr{}
	}
}
