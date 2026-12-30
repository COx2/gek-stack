package main

import (
	"bytes"
	"encoding/binary"
	"image/png"

	"yourgame/internal/icon"
)

func iconPNG(size int) []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, icon.Draw(size)) // メモリへの書き込みなので失敗しない
	return b.Bytes()
}

// ico は Windows のアイコンファイルを作ります。
func ico() []byte {
	sizes := []int{16, 24, 32, 48, 64, 128, 256}
	le := binary.LittleEndian
	head := le.AppendUint16(le.AppendUint16([]byte{0, 0}, 1), uint16(len(sizes)))
	var body []byte
	for _, n := range sizes {
		p := iconPNG(n)
		head = append(head, byte(n), byte(n), 0, 0) // 256 は 0 と書く
		head = le.AppendUint16(le.AppendUint16(head, 1), 32)
		head = le.AppendUint32(le.AppendUint32(head, uint32(len(p))), uint32(6+16*len(sizes)+len(body)))
		body = append(body, p...)
	}
	return append(head, body...)
}

// icns は macOS のアイコンファイルを作ります。
func icns() []byte {
	be := binary.BigEndian
	var body []byte
	for _, e := range []struct {
		kind string
		size int
	}{{"icp4", 16}, {"icp5", 32}, {"ic11", 32}, {"ic12", 64}, {"ic07", 128}, {"ic13", 256}, {"ic08", 256}, {"ic14", 512}, {"ic09", 512}, {"ic10", 1024}} {
		p := iconPNG(e.size)
		body = append(be.AppendUint32(append(body, e.kind...), uint32(len(p)+8)), p...)
	}
	return append(be.AppendUint32([]byte("icns"), uint32(len(body)+8)), body...)
}
