package sftp

import (
	"encoding/binary"
	"os"

	"github.com/pkg/sftp"
)

const (
	sftpAttributeSize = 1 << iota
	sftpAttributeOwner
	sftpAttributePermissions
	sftpAttributeTimes
)

// SETSTAT uses SFTP v3 attribute flags, not OPEN flags. Validate the
// fixed-width fields before reading permissions and reject extensions.
func setstatMode(request *sftp.Request) (os.FileMode, error) {
	const supported = sftpAttributeSize | sftpAttributeOwner | sftpAttributePermissions | sftpAttributeTimes
	if request.Flags&^uint32(supported) != 0 {
		return 0, sftp.ErrSSHFxBadMessage
	}
	offset := 0
	if request.Flags&sftpAttributeSize != 0 {
		offset += 8
	}
	if request.Flags&sftpAttributeOwner != 0 {
		offset += 8
	}
	length := offset
	if request.Flags&sftpAttributePermissions != 0 {
		length += 4
	}
	if request.Flags&sftpAttributeTimes != 0 {
		length += 8
	}
	if len(request.Attrs) != length {
		return 0, sftp.ErrSSHFxBadMessage
	}
	if request.Flags&sftpAttributePermissions == 0 {
		return 0, nil
	}
	attrs := sftp.FileStat{Mode: binary.BigEndian.Uint32(request.Attrs[offset:])}
	mode := attrs.FileMode()
	if mode.IsDir() {
		return 0o755, nil
	}
	if mode.Perm() == 0 {
		return 0o644, nil
	}
	return mode.Perm(), nil
}
