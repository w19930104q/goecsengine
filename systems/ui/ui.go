package uisystem

import (
	"math"
	"sort"

	c "github.com/x-hgg-x/goecsengine/components"
	w "github.com/x-hgg-x/goecsengine/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	ecs "github.com/x-hgg-x/goecs/v2"
)

type hitTarget struct {
	centerX       float64
	centerY       float64
	width         float64
	height        float64
	scaleX        float64
	scaleY        float64
	rotation      float64
	mouseReactive *c.MouseReactive
	depth         float64
}

// UISystem sets mouse reactive components
func UISystem(world w.World) {
	query := world.Manager.Join(world.Components.Engine.SpriteRender, world.Components.Engine.Transform, world.Components.Engine.MouseReactive)
	hits := make([]hitTarget, 0, query.Size())

	query.Visit(ecs.Visit(func(entity ecs.Entity) {
		sprite := world.Components.Engine.SpriteRender.Get(entity).(*c.SpriteRender)
		transform := world.Components.Engine.Transform.Get(entity).(*c.Transform)
		mouseReactive := world.Components.Engine.MouseReactive.Get(entity).(*c.MouseReactive)
		mouseReactive.Hovered = false
		mouseReactive.JustClicked = false

		screenWidth := float64(world.Resources.ScreenDimensions.Width)
		screenHeight := float64(world.Resources.ScreenDimensions.Height)

		offsetX, offsetY := transform.ComputeOriginOffset(screenWidth, screenHeight)
		centerX := offsetX + transform.Translation.X
		centerY := screenHeight - offsetY - transform.Translation.Y

		spriteWidth := float64(sprite.SpriteSheet.Sprites[sprite.SpriteNumber].Width)
		spriteHeight := float64(sprite.SpriteSheet.Sprites[sprite.SpriteNumber].Height)
		scaleX := transform.Scale1.X + 1
		scaleY := transform.Scale1.Y + 1

		hits = append(hits, hitTarget{
			centerX:       centerX,
			centerY:       centerY,
			width:         spriteWidth,
			height:        spriteHeight,
			scaleX:        scaleX,
			scaleY:        scaleY,
			rotation:      transform.Rotation,
			mouseReactive: mouseReactive,
			depth:         transform.Depth,
		})
	}))

	cursorX, cursorY := ebiten.CursorPosition()
	logicalCursorX, logicalCursorY := float64(cursorX), float64(cursorY)
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)

	topHit, ok := topSpriteHit(hits, logicalCursorX, logicalCursorY)
	if !ok {
		return
	}

	topHit.mouseReactive.Hovered = true
	topHit.mouseReactive.JustClicked = clicked
}

func topSpriteHit(hits []hitTarget, x, y float64) (hitTarget, bool) {
	hovered := make([]int, 0, len(hits))
	for i, hit := range hits {
		localX, localY, ok := pointToSpriteLocal(x, y, hit.centerX, hit.centerY, hit.scaleX, hit.scaleY, hit.rotation)
		if ok && -hit.width/2 <= localX && localX <= hit.width/2 &&
			-hit.height/2 <= localY && localY <= hit.height/2 {
			hovered = append(hovered, i)
		}
	}
	if len(hovered) == 0 {
		return hitTarget{}, false
	}

	sort.Slice(hovered, func(i, j int) bool {
		return hits[hovered[i]].depth < hits[hovered[j]].depth
	})
	return hits[hovered[len(hovered)-1]], true
}

// pointToSpriteLocal inverts the same center-scale-rotate-translate geometry
// used when rendering a sprite. The returned coordinates use the sprite center
// as origin and Ebiten's downward Y axis.
func pointToSpriteLocal(x, y, centerX, centerY, scaleX, scaleY, rotation float64) (localX, localY float64, ok bool) {
	if scaleX == 0 || scaleY == 0 {
		return 0, 0, false
	}

	dx := x - centerX
	dy := y - centerY
	cos := math.Cos(rotation)
	sin := math.Sin(rotation)

	// The renderer rotates by -rotation, so invert with +rotation.
	unrotatedX := cos*dx - sin*dy
	unrotatedY := sin*dx + cos*dy
	return unrotatedX / scaleX, unrotatedY / scaleY, true
}
