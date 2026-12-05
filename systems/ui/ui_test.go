package uisystem

import (
	"math"
	"testing"

	c "github.com/x-hgg-x/goecsengine/components"
)

func TestTopSpriteHitUsesTransformOrigin(t *testing.T) {
	target := c.MouseReactive{ID: "origin"}
	transform := c.NewTransform().SetTranslation(10, -20).SetOrigin(c.TransformOriginTopRight)
	screenWidth, screenHeight := 600.0, 400.0
	offsetX, offsetY := transform.ComputeOriginOffset(screenWidth, screenHeight)

	hits := []hitTarget{{
		centerX:       offsetX + transform.Translation.X,
		centerY:       screenHeight - offsetY - transform.Translation.Y,
		width:         20,
		height:        20,
		scaleX:        1,
		scaleY:        1,
		mouseReactive: &target,
	}}

	if _, ok := topSpriteHit(hits, 610, 20); !ok {
		t.Fatal("expected hit at the sprite position computed from its origin")
	}
}

func TestPointToSpriteLocalAppliesScale(t *testing.T) {
	x, y, ok := pointToSpriteLocal(115, 160, 100, 200, 1.5, 2, 0)
	if !ok {
		t.Fatal("expected scaled transform to be invertible")
	}
	if x != 10 || y != -20 {
		t.Fatalf("got local point (%v, %v), want (10, -20)", x, y)
	}
}

func TestPointToSpriteLocalAppliesRotation(t *testing.T) {
	x, y, ok := pointToSpriteLocal(101, 199, 100, 200, 1, 1, math.Pi/2)
	if !ok {
		t.Fatal("expected rotated transform to be invertible")
	}
	if math.Abs(x-1) > 1e-12 || math.Abs(y-1) > 1e-12 {
		t.Fatalf("got local point (%v, %v), want (1, 1)", x, y)
	}
}

func TestPointToSpriteLocalRejectsDegenerateScale(t *testing.T) {
	if _, _, ok := pointToSpriteLocal(10, 20, 0, 0, 0, 1, 0); ok {
		t.Fatal("expected zero X scale to be non-invertible")
	}
	if _, _, ok := pointToSpriteLocal(10, 20, 0, 0, 1, 0, 0); ok {
		t.Fatal("expected zero Y scale to be non-invertible")
	}
}

func TestTopSpriteHitReturnsOnlyHighestDepth(t *testing.T) {
	lower := c.MouseReactive{ID: "lower"}
	upper := c.MouseReactive{ID: "upper"}
	hits := []hitTarget{
		{
			centerX:       100,
			centerY:       100,
			width:         20,
			height:        20,
			scaleX:        1,
			scaleY:        1,
			mouseReactive: &lower,
			depth:         1,
		},
		{
			centerX:       100,
			centerY:       100,
			width:         20,
			height:        20,
			scaleX:        1,
			scaleY:        1,
			mouseReactive: &upper,
			depth:         2,
		},
	}

	hit, ok := topSpriteHit(hits, 100, 100)
	if !ok {
		t.Fatal("expected one overlapping sprite to be hit")
	}
	if hit.mouseReactive != &upper {
		t.Fatalf("got hit target %q, want %q", hit.mouseReactive.ID, upper.ID)
	}
}

func TestTopSpriteHitUsesScaledBounds(t *testing.T) {
	target := c.MouseReactive{ID: "scaled"}
	hits := []hitTarget{{
		centerX:       100,
		centerY:       100,
		width:         20,
		height:        20,
		scaleX:        2,
		scaleY:        0.5,
		mouseReactive: &target,
	}}

	if _, ok := topSpriteHit(hits, 115, 103); !ok {
		t.Fatal("expected point inside the scaled sprite bounds to hit")
	}
	if _, ok := topSpriteHit(hits, 121, 100); ok {
		t.Fatal("expected point outside the scaled sprite bounds to miss")
	}
}
