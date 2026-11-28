// Copyright (c) 2026 The utreexo developers
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package bip183

import (
	"bytes"
	"testing"

	"github.com/btcsuite/btcd/wire/v2"
	"github.com/utreexo/utreexo"
	"github.com/utreexo/utreexod/bip182"
)

// TestMsgUtreexoTxEncodeLeavesTxAlone checks that encoding a utreexo tx doesn't
// change the transaction it carries. The server builds the message around a
// copy of the mempool's MsgTx, which shares its TxIns, and may send it to
// several peers: every encoding must give the same bytes, and the mempool's
// transaction must keep its outpoints.
func TestMsgUtreexoTxEncodeLeavesTxAlone(t *testing.T) {
	tx := wire.NewMsgTx(2)
	confirmed := wire.OutPoint{
		Hash:  *newHashFromStr("0ded9d5f07aeaedcada140524744eab37eebf1a84f30fa234d38aa7723a10f1a"),
		Index: 3,
	}
	unconfirmed := wire.OutPoint{
		Hash:  *newHashFromStr("17412114821f8bc03f4e5d2043311ab90f08a6a12300bc1447cb1b79f63ffe2c"),
		Index: 1,
	}
	tx.AddTxIn(wire.NewTxIn(&confirmed, nil, wire.TxWitness{{0x01}}))
	tx.AddTxIn(wire.NewTxIn(&unconfirmed, nil, wire.TxWitness{{0x02}}))
	tx.AddTxOut(wire.NewTxOut(1000, []byte{0x51}))
	txHash := tx.TxHash()

	unconfirmedLeaf := bip182.LeafData{}
	unconfirmedLeaf.SetUnconfirmed()
	msg := MsgUtreexoTx{
		// The struct copied, its TxIns shared, as the server does.
		MsgTx: *tx,
		AccProof: utreexo.Proof{
			Targets: []uint64{5},
			Proof:   []utreexo.Hash{{0xaa}},
		},
		LeafDatas: []bip182.LeafData{
			{
				OutPoint:              confirmed,
				Height:                976776,
				Amount:                200000000,
				ReconstructablePkType: bip182.OtherTy,
				PkScript:              []byte{0x51},
			},
			unconfirmedLeaf,
		},
	}

	var first, second bytes.Buffer
	if err := msg.BtcEncode(&first, 0, wire.WitnessEncoding); err != nil {
		t.Fatalf("first encoding: %v", err)
	}
	if err := msg.BtcEncode(&second, 0, wire.WitnessEncoding); err != nil {
		t.Fatalf("second encoding: %v", err)
	}
	if !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Fatalf("the second encoding differs from the first:\n%x\n%x",
			first.Bytes(), second.Bytes())
	}

	// The transaction the message was built around kept its outpoints.
	if tx.TxIn[0].PreviousOutPoint != confirmed ||
		tx.TxIn[1].PreviousOutPoint != unconfirmed {
		t.Fatalf("encoding changed the transaction's outpoints: %v, %v",
			tx.TxIn[0].PreviousOutPoint, tx.TxIn[1].PreviousOutPoint)
	}
	if tx.TxHash() != txHash {
		t.Fatalf("encoding changed the transaction's hash")
	}

	// A peer decodes the same transaction, its unconfirmed input marked.
	var decoded MsgUtreexoTx
	if err := decoded.BtcDecode(bytes.NewReader(second.Bytes()), 0,
		wire.WitnessEncoding); err != nil {
		t.Fatalf("decoding: %v", err)
	}
	if decoded.TxHash() != txHash {
		t.Fatalf("decoded tx %v, want %v", decoded.TxHash(), txHash)
	}
	if decoded.LeafDatas[0].IsUnconfirmed() || !decoded.LeafDatas[1].IsUnconfirmed() {
		t.Fatalf("decoded the wrong inputs as unconfirmed")
	}
}
