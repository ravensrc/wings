package sftp

import (
	"encoding/binary"
	"errors"
	"testing"

	"github.com/pkg/sftp"
)

const sftpAttributeExtended = 1 << 31

func TestCombinedSetstatAttributes(t *testing.T) {
	r := sftp.NewRequest("Setstat", "/file")
	r.Flags = sftpAttributeSize | sftpAttributeOwner | sftpAttributePermissions | sftpAttributeTimes
	r.Attrs = make([]byte, 28)
	binary.BigEndian.PutUint32(r.Attrs[16:], 0o640)
	mode, err := setstatMode(r)
	if err != nil || mode != 0o640 {
		t.Fatalf("mode %o: %v", mode, err)
	}
	for n := 0; n < 28; n++ {
		r.Attrs = r.Attrs[:n]
		if _, err := setstatMode(r); !errors.Is(err, sftp.ErrSSHFxBadMessage) {
			t.Fatalf("accepted %d bytes", n)
		}
	}
	r.Flags = sftpAttributeTimes
	r.Attrs = make([]byte, 8)
	if mode, err := setstatMode(r); mode != 0 || err != nil {
		t.Fatalf("time-only update requested chmod %o: %v", mode, err)
	}
}
