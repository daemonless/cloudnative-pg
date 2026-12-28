//go:build freebsd

package compatibility

// SetCoredumpFilter is a no-op on FreeBSD (no /proc/self/coredump_filter).
func SetCoredumpFilter(_ string) error {
	return nil
}
