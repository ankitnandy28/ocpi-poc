package emsp

// limiting a string to max n characters. This add three dot puntuation mark when string be shortened;
func truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}

	if len(s) <= n {
		return s
	}

	return s[:n] + "..."
}
