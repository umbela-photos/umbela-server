package vault

import (
	"testing"

	pb "umbela-server/internal/api/pb"
	"umbela-server/internal/crypto"

	"google.golang.org/protobuf/proto"
)

// A row that opens with the key but holds anything else than an item must be an
// error, not a panic.
func FuzzOpenRow(f *testing.F) {
	kek := make([]byte, 32)
	valid, _ := proto.Marshal(&pb.Item{})
	f.Add(valid)
	f.Add([]byte{})
	f.Add([]byte{0xff, 0xff, 0xff})
	f.Add([]byte{0x0a, 0x05, 0x01})
	adder := &photoAdder{kek: kek}
	f.Fuzz(func(t *testing.T, data []byte) {
		sealed, err := crypto.EncryptBlob(data, kek, "row")
		if err != nil {
			t.Fatal(err)
		}
		item, err := adder.open("row", sealed)
		if err != nil {
			return
		}
		fromNewer(item.ProtoReflect())
		fileNames(item)
		if _, err := proto.Marshal(item); err != nil {
			t.Fatalf("an opened row does not seal again: %v", err)
		}
	})
}

// Bytes that are not a sealed row never open.
func FuzzOpenSealed(f *testing.F) {
	kek := make([]byte, 32)
	f.Add([]byte{})
	f.Add(make([]byte, 28))
	adder := &photoAdder{kek: kek}
	f.Fuzz(func(t *testing.T, sealed []byte) {
		if _, err := adder.open("row", sealed); err == nil {
			t.Fatalf("forged row opened: %x", sealed)
		}
	})
}
