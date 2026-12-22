package torrent

import (
	"testing"

	pp "github.com/anacrolix/torrent/peer_protocol"
)

func TestForgetChunksRequestsThemAgain(t *testing.T) {
	cn := chokeFixture(2)
	defer stopChokeFixture(cn)
	tor := cn.t
	chunk := func(piece, i int) request {
		return request{pp.Integer(piece), chunkSpec{pp.Integer(i) * tor.chunkSize, tor.chunkSize}}
	}
	for i := 0; i < 3; i++ {
		tor.pieces[0].unpendChunkIndex(i)
	}
	tor.pieces[1].unpendChunkIndex(0)

	tor.Piece(0).ForgetChunks()

	for i := 0; i < 3; i++ {
		if tor.haveChunk(chunk(0, i)) {
			t.Errorf("chunk %d still counts as received", i)
		}
	}
	if !tor.haveChunk(chunk(1, 0)) {
		t.Error("another piece lost its chunk")
	}
}
