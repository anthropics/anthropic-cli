package securelint

// The files that each ban lets off, as paths from the root of the module.

// securefs neither opens a file to lock nor tightens a directory's mode, as apply_cache.go does.
var rawFSFiles = []string{
	"pkg/cmd/apply_cache.go",
	// It writes the man pages for packaging.
	"pkg/cmd/cmd.go",
}

// on_work_script.go runs the script that the operator chose. secureprocess.OpenURL opens no local file, as open_file.go
// does.
var rawProcessFiles = []string{
	"pkg/cmd/on_work_script.go",
	"pkg/cmd/open_file.go",
}
