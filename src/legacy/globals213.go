package legacy

// Functions of the opens, the closes and the seeks of the file of the prefabs of the mapgen, and
// the skips of the lines of the files of the monsters and of the mapgen, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

// seekSet is SEEK_SET of the C code (of stdio.h, which defs.h does not include), for nox_fs_fseek.
const seekSet = 0

func sub_517140(a1 *FILE) int32 {
	// Skips the bytes of the file a1 up to a new line (of 0: the last error) or a last error set
	// (-1), of the reads of one byte (of 0 of a failed read).
	var result int
	for {
		var b int8
		nox_binfile_fread_408E40(&b, 1, 1, a1)
		result = nox_binfile_lastErr_409370(a1)
		if result == -1 || uint8(b) == 10 {
			break
		}
	}
	return int32(result)
}

