package crypto

import (
	"bytes"
	"testing"
)

// Whatever is sealed opens to the same bytes, and only under the same id.
func FuzzBlobRoundTrip(f *testing.F) {
	f.Add([]byte("hello"), "a")
	f.Add([]byte{}, "")
	f.Add(bytes.Repeat([]byte{1}, 1020), "b")
	f.Add(bytes.Repeat([]byte{1}, 1021), "b")
	kek := make([]byte, 32)
	f.Fuzz(func(t *testing.T, data []byte, id string) {
		sealed, err := EncryptBlob(data, kek, id)
		if err != nil {
			t.Fatal(err)
		}
		if (len(sealed)-28)%padBlock != 0 {
			t.Fatalf("%d bytes are not padded: %d", len(data), len(sealed))
		}
		got, err := DecryptBlob(sealed, kek, id)
		if err != nil || !bytes.Equal(got, data) {
			t.Fatalf("round trip: %v", err)
		}
		if _, err := DecryptBlob(sealed, kek, id+"x"); err == nil {
			t.Fatal("a blob opened under another id")
		}
	})
}

// Bytes from the network or the disk never panic, and what opens is never
// longer than what was stored.
func FuzzDecryptBlob(f *testing.F) {
	kek := make([]byte, 32)
	sealed, _ := EncryptBlob([]byte("hello"), kek, "a")
	f.Add(sealed, "a")
	f.Add(sealed[:12], "a")
	f.Add([]byte{}, "")
	f.Fuzz(func(t *testing.T, encrypted []byte, id string) {
		if data, err := DecryptBlob(encrypted, kek, id); err == nil && len(data) > len(encrypted) {
			t.Fatalf("%d bytes opened to %d", len(encrypted), len(data))
		}
	})
}

// One flipped bit anywhere in a sealed blob must be noticed.
func FuzzBlobTamper(f *testing.F) {
	f.Add([]byte("hello"), 0, byte(1))
	f.Add([]byte("hello"), 40, byte(0x80))
	kek := make([]byte, 32)
	f.Fuzz(func(t *testing.T, data []byte, pos int, flip byte) {
		sealed, err := EncryptBlob(data, kek, "a")
		if err != nil {
			t.Fatal(err)
		}
		if flip == 0 {
			return
		}
		if pos < 0 {
			pos = -(pos + 1)
		}
		sealed[pos%len(sealed)] ^= flip
		if _, err := DecryptBlob(sealed, kek, "a"); err == nil {
			t.Fatal("a tampered blob opened")
		}
	})
}

func FuzzGCM(f *testing.F) {
	f.Add([]byte("hello"), []byte("aad"))
	f.Add([]byte{}, []byte{})
	key := make([]byte, 32)
	f.Fuzz(func(t *testing.T, data, aad []byte) {
		sealed, err := SealGCM(data, key, aad)
		if err != nil {
			t.Fatal(err)
		}
		got, err := OpenGCM(sealed, key, aad)
		if err != nil || !bytes.Equal(got, data) {
			t.Fatalf("round trip: %v", err)
		}
	})
}
