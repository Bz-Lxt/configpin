package wal

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
)

// Magic 是 WAL 帧的魔数，用于校验帧头。
const Magic uint32 = 0x50594152

// Payload 是每条 WAL 记录承载的操作载荷，覆盖 put/pin/rollback 三种写动作。
type Payload struct {
	Key     string `json:"key"`
	Version int64  `json:"version"`
	Value   string `json:"value,omitempty"`
	Stamp   string `json:"stamp"`
}

// Record 是单条预写日志记录。
type Record struct {
	Op    string          `json:"op"`
	Seq   uint64          `json:"seq"`
	Body  json.RawMessage `json:"body"`
	Stamp string          `json:"stamp"`
}

// Encode 把记录编码为带魔数与长度前缀的二进制帧。
func Encode(rec Record) ([]byte, error) {
	payload, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	buf := make([]byte, 8+len(payload))
	binary.BigEndian.PutUint32(buf[0:4], Magic)
	binary.BigEndian.PutUint32(buf[4:8], uint32(len(payload)))
	copy(buf[8:], payload)
	return buf, nil
}

// Decode 解析一帧二进制为记录，校验魔数与长度。
func Decode(frame []byte) (Record, error) {
	if len(frame) < 8 {
		return Record{}, fmt.Errorf("short frame")
	}
	if binary.BigEndian.Uint32(frame[0:4]) != Magic {
		return Record{}, fmt.Errorf("bad magic")
	}
	n := binary.BigEndian.Uint32(frame[4:8])
	if int(n) != len(frame)-8 {
		return Record{}, fmt.Errorf("length mismatch")
	}
	var rec Record
	if err := json.Unmarshal(frame[8:], &rec); err != nil {
		return Record{}, err
	}
	return rec, nil
}

// EncodePayload 把载荷序列化为 json.RawMessage，便于构造 Record.Body。
func EncodePayload(p Payload) (json.RawMessage, error) {
	b, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(b), nil
}

// DecodePayload 把 Record.Body 反序列化为载荷。
func DecodePayload(rec Record) (Payload, error) {
	var p Payload
	if err := json.Unmarshal(rec.Body, &p); err != nil {
		return Payload{}, err
	}
	return p, nil
}
