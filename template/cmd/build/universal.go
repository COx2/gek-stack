package main

import (
	"bytes"
	"debug/macho"
	"encoding/binary"
	"fmt"
)

// universal joins several Mach-O files into one universal binary, in the same form as lipo on macOS.
func universal(slices ...[]byte) ([]byte, error) {
	const align = 14 // start each binary at a multiple of 2^14 bytes (the page size of Apple silicon)
	pad := func(b *bytes.Buffer) { b.Write(make([]byte, -b.Len()&(1<<align-1))) }
	head := []uint32{macho.MagicFat, uint32(len(slices))}
	var body bytes.Buffer
	body.Write(make([]byte, 8+20*len(slices))) // leave room for the header
	for _, s := range slices {
		f, err := macho.NewFile(bytes.NewReader(s))
		if err != nil {
			return nil, fmt.Errorf("can't read the Mach-O file: %w", err)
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
