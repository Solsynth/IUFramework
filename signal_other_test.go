//go:build !unix

package iuf

// systemTerm is a helper process for TestSystemTerm, which runs on Unix only.
func systemTerm(string) {}
