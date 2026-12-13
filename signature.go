//go:build !libsecp256k1

package nostr

import (
	"crypto/sha256"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcec/v2/schnorr"
	"github.com/decred/dcrd/dcrec/secp256k1/v4"
)

// VerifySignature checks that the signature is valid for the event body.
//
// It ignores evt.ID and recomputes the body hash, so a caller that also wants
// to validate the ID should use VerifyIDAndSignature: that serializes the event
// once instead of twice.
func (evt Event) VerifySignature() bool {
	hash := sha256.Sum256(evt.Serialize())
	return verifySchnorr(hash, evt.Sig, evt.PubKey)
}

// VerifyIDAndSignature checks that the event body hashes to evt.ID and that the
// signature is valid, serializing the event exactly once.
//
// Ingest paths verify both after decoding an event. CheckID followed by
// VerifySignature serializes the whole event twice, which dominates the
// allocation profile of a busy relay stream.
func (evt Event) VerifyIDAndSignature() bool {
	hash := sha256.Sum256(evt.Serialize())
	if ID(hash) != evt.ID {
		return false
	}
	return verifySchnorr(hash, evt.Sig, evt.PubKey)
}

// verifySchnorr checks a schnorr signature over a precomputed event hash.
func verifySchnorr(hash [32]byte, sigBytes [64]byte, pubKey PubKey) bool {
	// read and check pubkey
	var x, y secp256k1.FieldVal
	if overflow := x.SetByteSlice(pubKey[0:32]); overflow {
		return false
	}
	if !secp256k1.DecompressY(&x, false, &y) {
		return false
	}
	pubkey := secp256k1.NewPublicKey(&x, &y)

	// read signature
	var r btcec.FieldVal
	if overflow := r.SetByteSlice(sigBytes[0:32]); overflow {
		return false
	}
	var s btcec.ModNScalar
	s.SetByteSlice(sigBytes[32:64])
	sig := schnorr.NewSignature(&r, &s)

	return sig.Verify(hash[:], pubkey)
}

// Sign signs an event with a given privateKey.
//
// It sets the event's ID, PubKey, and Sig fields.
//
// Returns an error if the private key is invalid or if signing fails.
func (evt *Event) Sign(secretKey [32]byte) error {
	if evt.Tags == nil {
		evt.Tags = make(Tags, 0)
	}

	sk, pk := btcec.PrivKeyFromBytes(secretKey[:])
	pkBytes := pk.SerializeCompressed()[1:]
	evt.PubKey = PubKey(pkBytes)

	h := sha256.Sum256(evt.Serialize())
	sig, err := schnorr.Sign(sk, h[:], schnorr.FastSign())
	if err != nil {
		return err
	}

	evt.ID = h
	sigb := sig.Serialize()
	evt.Sig = [64]byte(sigb)

	return nil
}
