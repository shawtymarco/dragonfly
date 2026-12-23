package player

import (
	"testing"
	"time"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
)

// TestBlockReach clicks and breaks blocks at growing distances. The player
// stands at x=0.5 with the eyes at y=65.62, so the near face of the block at
// {x, 65, 0} is x-0.5 blocks away.
func TestBlockReach(t *testing.T) {
	for _, test := range []struct {
		name  string
		reach float64
		x     int
		want  bool
	}{
		{name: "default_near", x: 7, want: true},
		{name: "default_far", x: 9},
		{name: "extended_near", reach: 30, x: 7, want: true},
		{name: "extended_past_default", reach: 30, x: 9, want: true},
		// The centre of the clicked block is 30.5 away, its face is not.
		{name: "extended_at_limit", reach: 30, x: 30, want: true},
		{name: "extended_past_limit", reach: 30, x: 31},
		{name: "never_below_default", reach: 1, x: 7, want: true},
		{name: "reset", reach: -1, x: 9},
	} {
		t.Run(test.name, func(t *testing.T) {
			w := world.Config{Synchronous: true}.New()
			t.Cleanup(func() { _ = w.Close() })
			if err := w.Do(func(tx *world.Tx) {
				p, _, closePlayer := sessionPlayer(tx, mgl64.Vec3{0.5, 64, 0.5}, 50*time.Millisecond)
				defer closePlayer()
				other, _, closeOther := sessionPlayer(tx, mgl64.Vec3{0.5, 64, 0.5}, 50*time.Millisecond)
				defer closeOther()
				p.SetBlockReach(test.reach)

				clicked := cube.Pos{test.x, 65, 0}
				placed := clicked.Side(cube.FaceUp)
				tx.SetBlock(clicked, block.Dirt{}, nil)
				for _, pl := range []*Player{p, other} {
					pl.SetHeldItems(item.NewStack(block.Stone{}, 64), item.Stack{})
				}

				p.UseItemOnBlock(clicked, cube.FaceUp, mgl64.Vec3{0, 1, 0.5})
				if _, ok := tx.Block(placed).(block.Stone); ok != test.want {
					t.Errorf("placed = %v, want %v", ok, test.want)
				}
				tx.SetBlock(placed, nil, nil)

				if test.x > 8 {
					other.UseItemOnBlock(clicked, cube.FaceUp, mgl64.Vec3{0, 1, 0.5})
					if _, ok := tx.Block(placed).(block.Air); !ok {
						t.Error("the reach of one player extended another's")
					}
				}

				p.StartBreaking(clicked, cube.FaceWest)
				p.FinishBreaking()
				if _, ok := tx.Block(clicked).(block.Air); ok != test.want {
					t.Errorf("broken = %v, want %v", ok, test.want)
				}
			}).Wait(t.Context()); err != nil {
				t.Fatal(err)
			}
		})
	}
}
