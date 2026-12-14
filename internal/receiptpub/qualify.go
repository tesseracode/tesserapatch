package receiptpub

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// fsInfo is one statfs qualification result.
type fsInfo struct {
	// Name is the filesystem type name ("ext4", "apfs", or a
	// description of an unqualified type).
	Name string
	// Dev is the directory's device number.
	Dev uint64
	// Supported is set only for a qualified local filesystem.
	Supported bool
}

// Qualified filesystem names.
const (
	fsExt4 = "ext4"
	fsAPFS = "apfs"
)

// qualifyRoot statfs-qualifies dir. label names the directory for the
// statfs injection seam ("lane" or "final").
func qualifyRoot(label string, dir *os.Root) (fsInfo, error) {
	f, err := dir.Open(".")
	if err != nil {
		return fsInfo{}, ioError(err, "open %s directory for statfs", label)
	}
	defer f.Close()
	info, err := platformStatfs(f)
	if statfsFault != nil {
		info, err = statfsFault(label, info, err)
	}
	if err != nil {
		return fsInfo{}, &Error{Code: CodeUnsupportedFilesystem, Detail: "cannot qualify the " + label + " directory's filesystem", Err: err}
	}
	if !info.Supported {
		return fsInfo{}, refusef(CodeUnsupportedFilesystem, "the %s directory is on %q; publication requires Linux ext4 or macOS APFS (no fallback)", label, info.Name)
	}
	return info, nil
}

// qualifyPair requires both directories on one qualified filesystem.
func qualifyPair(lane, final *os.Root) error {
	l, err := qualifyRoot("lane", lane)
	if err != nil {
		return err
	}
	f, err := qualifyRoot("final", final)
	if err != nil {
		return err
	}
	if l.Dev != f.Dev || l.Name != f.Name {
		return refusef(CodeCrossDevice, "lane and final directories are on different devices (%d, %d)", l.Dev, f.Dev)
	}
	return nil
}

// linuxDevNumbers splits a Linux st_dev into major and minor numbers
// (glibc gnu_dev_major/gnu_dev_minor encoding).
func linuxDevNumbers(dev uint64) (major, minor uint64) {
	major = (dev>>8)&0xfff | (dev>>32)&0xfffff000
	minor = dev&0xff | (dev>>12)&0xffffff00
	return major, minor
}

// mountFSTypes returns the filesystem type of every /proc/self/mountinfo
// entry whose major:minor matches.
const maxMountinfoBytes = 8 << 20

func readMountinfo(r io.Reader) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, maxMountinfoBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxMountinfoBytes {
		return nil, fmt.Errorf("mountinfo exceeds %d bytes", maxMountinfoBytes)
	}
	return b, nil
}

func mountFSTypes(mountinfo []byte, major, minor uint64) []string {
	if len(mountinfo) == 0 || len(mountinfo) > maxMountinfoBytes || mountinfo[len(mountinfo)-1] != '\n' {
		return []string{"incomplete-mountinfo"}
	}
	want := strconv.FormatUint(major, 10) + ":" + strconv.FormatUint(minor, 10)
	var types []string
	for _, line := range bytes.Split(mountinfo[:len(mountinfo)-1], []byte("\n")) {
		// Kernel fields use ASCII spaces; path whitespace is octal-escaped.
		fields := strings.Split(string(line), " ")
		if len(fields) < 10 {
			return []string{"malformed-mountinfo"}
		}
		for _, f := range fields {
			if f == "" || strings.ContainsAny(f, "\t\r\x00") {
				return []string{"malformed-mountinfo"}
			}
		}
		sep := -1
		for i := 6; i < len(fields); i++ {
			if fields[i] == "-" {
				sep = i
				break
			}
		}
		if sep < 0 || len(fields) != sep+4 {
			return []string{"malformed-mountinfo"}
		}
		if !strings.HasPrefix(fields[3], "/") || !strings.HasPrefix(fields[4], "/") {
			return []string{"malformed-mountinfo"}
		}
		for _, f := range []string{fields[0], fields[1]} {
			if n, err := strconv.ParseUint(f, 10, 64); err != nil || strconv.FormatUint(n, 10) != f {
				return []string{"malformed-mountinfo"}
			}
		}
		dev := strings.Split(fields[2], ":")
		if len(dev) != 2 {
			return []string{"malformed-mountinfo"}
		}
		for _, f := range dev {
			if n, err := strconv.ParseUint(f, 10, 32); err != nil || strconv.FormatUint(n, 10) != f {
				return []string{"malformed-mountinfo"}
			}
		}
		if fields[2] == want {
			types = append(types, fields[sep+1])
		}
	}
	return types
}

// ext4FromMountinfo qualifies a device as ext4 only when at least one
// mount entry matches and every matching entry names ext4 (statfs's
// 0xEF53 magic is shared by ext2, ext3 and ext4).
func ext4FromMountinfo(mountinfo []byte, dev uint64) (string, bool) {
	major, minor := linuxDevNumbers(dev)
	types := mountFSTypes(mountinfo, major, minor)
	if len(types) == 0 {
		return "unlisted-device", false
	}
	for _, t := range types {
		if t != fsExt4 {
			return t, false
		}
	}
	return fsExt4, true
}
