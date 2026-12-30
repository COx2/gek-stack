package main

import (
	"bytes"
	"debug/macho"
	"encoding/binary"
	"testing"
)

// object is the smallest possible Mach-O, with nothing in it.
func object(cpu macho.Cpu, sub, tail uint32) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, []uint32{macho.Magic64, uint32(cpu), sub, uint32(macho.TypeExec), 0, 0, 0, 0, tail})
	return b.Bytes()
}

func TestUniversal(t *testing.T) {
	in := [][]byte{object(macho.CpuAmd64, 3, 1), object(macho.CpuArm64, 0, 2)}
	out, err := universal(in...)
	if err != nil {
		t.Fatal(err)
	}
	f, err := macho.NewFatFile(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Arches) != 2 || f.Arches[0].Cpu != macho.CpuAmd64 || f.Arches[1].Cpu != macho.CpuArm64 {
		t.Fatalf("arches: %v", f.Arches)
	}
	for i, a := range f.Arches {
		if a.Offset%(1<<14) != 0 || !bytes.Equal(out[a.Offset:a.Offset+a.Size], in[i]) {
			t.Errorf("%v: offset %d size %d", a.Cpu, a.Offset, a.Size)
		}
	}
	if _, err := universal([]byte("not a Mach-O file")); err == nil {
		t.Error("no error for a broken file")
	}
}
