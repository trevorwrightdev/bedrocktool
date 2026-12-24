package pcap2

import (
	"encoding/binary"
	"errors"
	"testing"

	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func protoPayload(p int32) []byte {
	return binary.BigEndian.AppendUint32(nil, uint32(p))
}

func TestCheckProtocol(t *testing.T) {
	if err := checkProtocol(packet.IDRequestNetworkSettings, protoPayload(protocol.CurrentProtocol)); err != nil {
		t.Fatalf("current protocol rejected: %v", err)
	}
	err := checkProtocol(packet.IDRequestNetworkSettings, protoPayload(786))
	var wrong ErrWrongProtocol
	if !errors.As(err, &wrong) || wrong.Protocol != 786 {
		t.Fatalf("old protocol: got %v", err)
	}
	// other packets are never checked
	if err := checkProtocol(packet.IDLogin, protoPayload(786)); err != nil {
		t.Fatalf("login checked: %v", err)
	}
}

func TestReplayStartGamePreservesVoxelShapes(t *testing.T) {
	r := &ReplayConnector{}
	shapes := &packet.VoxelShapes{NameMap: []protocol.VoxelShapeNameEntry{{Name: "test", ID: 2}}}
	if _, handled, err := r.handleLoginSequence(shapes); err != nil || !handled {
		t.Fatalf("voxel shapes: handled=%v err=%v", handled, err)
	}
	start := &packet.StartGame{LevelID: "level", WorldSeed: -12345,
		ServerJoinInformation: protocol.Option(protocol.ServerJoinInformation{
			ManagedChatJoinInfo: protocol.Option(protocol.ManagedChatJoinInfo{Enabled: true}),
		}),
	}
	if _, _, err := r.handleLoginSequence(start); err != nil {
		t.Fatal(err)
	}
	data := r.gameData
	if len(data.VoxelShapes.NameMap) != 1 || data.VoxelShapes.NameMap[0] != shapes.NameMap[0] ||
		data.LevelID != start.LevelID || !data.ManagedChatEnabled || data.WorldSeed != start.WorldSeed {
		t.Fatal("replay lost login data")
	}
}
