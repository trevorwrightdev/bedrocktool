package proxy

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/df-mc/go-nethernet/endpoint"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

// Exercise the same signaling and login sequence as the local Bedrock client.
func TestNetherNetSpawn(t *testing.T) {
	if testing.Short() {
		t.Skip("local WebRTC handshake")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	ep := endpoint.NewHandler()
	server := httptest.NewServer(ep)
	defer server.Close()
	listener, err := (minecraft.ListenConfig{AuthenticationDisabled: true}).ListenNetwork(
		minecraft.NetherNet{Signaling: ep}, server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	shape := protocol.VoxelShapeNameEntry{Name: "test", ID: 1}
	done := make(chan error, 1)
	go func() {
		conn, err := listener.AcceptMinecraft()
		if err == nil {
			err = conn.StartGameContext(ctx, minecraft.GameData{
				EntityRuntimeID: 1, EntityUniqueID: 1, LevelID: "level",
				VoxelShapes: protocol.VoxelShapes{NameMap: []protocol.VoxelShapeNameEntry{shape}},
			})
		}
		done <- err
	}()
	client, err := (minecraft.Dialer{}).DialContextNetwork(ctx, minecraft.NetherNet{}, server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if err := client.DoSpawnContext(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	data := client.GameData()
	if data.LevelID != "level" || len(data.VoxelShapes.NameMap) != 1 || data.VoxelShapes.NameMap[0] != shape {
		t.Fatal("missing level ID or voxel shapes after spawning")
	}
}
