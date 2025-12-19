package blowfish

// #cgo pkg-config: libcrypto
// #cgo CFLAGS: -Wno-deprecated-declarations
// #include <openssl/blowfish.h>
import "C"

import (
	"crypto/cipher"
	"unsafe"
)

type Blowfish struct {
	key C.BF_KEY
}

var _ cipher.Block = (*Blowfish)(nil)

func New(key []byte) *Blowfish {
	b := new(Blowfish)

	var p *C.uchar
	if len(key) != 0 {
		p = (*C.uchar)(unsafe.Pointer(&key[0]))
	}

	C.BF_set_key(&b.key, C.int(len(key)), p)
	return b
}

func (*Blowfish) BlockSize() int { return 8 }

func (b *Blowfish) Encrypt(dst, src []byte) {
	if len(src) < 8 {
		panic("blowfish: input not full block")
	}
	if len(dst) < 8 {
		panic("blowfish: output not full block")
	}

	C.BF_ecb_encrypt(
		(*C.uchar)(unsafe.Pointer(&src[0])),
		(*C.uchar)(unsafe.Pointer(&dst[0])),
		&b.key,
		C.int(C.BF_ENCRYPT),
	)
}

func (b *Blowfish) Decrypt(dst, src []byte) {
	if len(src) < 8 {
		panic("blowfish: input not full block")
	}
	if len(dst) < 8 {
		panic("blowfish: output not full block")
	}

	C.BF_ecb_encrypt(
		(*C.uchar)(unsafe.Pointer(&src[0])),
		(*C.uchar)(unsafe.Pointer(&dst[0])),
		&b.key,
		C.int(C.BF_DECRYPT),
	)
}
