// Package memfs is a read-only in-memory filesystem. Files are baked
// into the kernel image at build time by `go generate` (see tools/embed.go),
// which writes files_gen.go.
package memfs

// File is one entry in the filesystem.
type File struct {
	Name string
	Data []byte
}

// Files holds every entry. Populated by files_gen.go.
var Files []File

// Find returns the file with the given name, or nil if absent.
//
//go:nosplit
func Find(name string) *File {
	for i := range Files {
		if Files[i].Name == name {
			return &Files[i]
		}
	}
	return nil
}
