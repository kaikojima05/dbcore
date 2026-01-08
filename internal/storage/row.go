package storage

import "encoding/binary"

type Row struct {
	ID   uint32
	Data [32]byte
}

func (r *Row) Serialize() []byte {
	buf := make([]byte, 36)
	binary.BigEndian.PutUint32(buf[0:4], r.ID)
	copy(buf[4:], r.Data[:])
	return buf
}
