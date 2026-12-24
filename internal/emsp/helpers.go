package emsp

// limiting string to n bytes and appends an ellipsis when it is shortened. It is used for compact log and display text, not for slicing UTF-8 by rune count
func truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
