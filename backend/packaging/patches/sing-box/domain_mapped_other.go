//go:build !darwin || !with_low_memory

package domain

func (m *Matcher) MapReadOnly(dir string) error { return nil }
