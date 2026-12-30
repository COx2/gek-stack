package main

import (
	"bytes"
	"debug/macho"
	"encoding/binary"
	"fmt"
)

// universal は macOS の lipo と同じ形式で、複数の Mach-O を 1 つのユニバーサルバイナリにまとめます。
func universal(slices ...[]byte) ([]byte, error) {
	const align = 14 // 各バイナリを 2^14 バイト境界に置く (Apple シリコンのページの大きさ)
	pad := func(b *bytes.Buffer) { b.Write(make([]byte, -b.Len()&(1<<align-1))) }
	head := []uint32{macho.MagicFat, uint32(len(slices))}
	var body bytes.Buffer
	body.Write(make([]byte, 8+20*len(slices))) // ヘッダーの場所を空けておく
	for _, s := range slices {
		f, err := macho.NewFile(bytes.NewReader(s))
		if err != nil {
			return nil, fmt.Errorf("Mach-O を読めません: %w", err)
		}
		pad(&body)
		head = append(head, uint32(f.Cpu), f.SubCpu, uint32(body.Len()), uint32(len(s)), align)
		body.Write(s)
	}
	out := body.Bytes()
	for i, v := range head {
		binary.BigEndian.PutUint32(out[4*i:], v)
	}
	return out, nil
}
