package spritesystem

import (
	"image"
	"sort"

	c "github.com/x-hgg-x/goecsengine/components"
	w "github.com/x-hgg-x/goecsengine/world"

	"github.com/hajimehoshi/ebiten/v2"
	ecs "github.com/x-hgg-x/goecs/v2"
)

type spriteDepth struct {
	sprite *c.SpriteRender
	depth  float64
}

// RenderSpriteSystem draws images.
// Images are drawn in ascending order of depth.
// Images with higher depth are thus drawn above images with lower depth.
func RenderSpriteSystem(world w.World, screen *ebiten.Image) {
	sprites := world.Manager.Join(world.Components.Engine.SpriteRender, world.Components.Engine.Transform)

	// Copy query slice into a struct slice for sorting
	iSprite := 0
	spritesDepths := make([]spriteDepth, sprites.Size())
	sprites.Visit(ecs.Visit(func(entity ecs.Entity) {
		spritesDepths[iSprite] = spriteDepth{
			sprite: world.Components.Engine.SpriteRender.Get(entity).(*c.SpriteRender),
			depth:  world.Components.Engine.Transform.Get(entity).(*c.Transform).Depth,
		}
		iSprite++
	}))

	// Sort by increasing values of depth
	sort.Slice(spritesDepths, func(i, j int) bool {
		return spritesDepths[i].depth < spritesDepths[j].depth
	})

	// Sprites with higher values of depth are drawn later so they are on top
	for _, st := range spritesDepths {
		drawImageWithWrap(screen, st.sprite)
	}
}

// drawImageWithWrap draws a sprite rectangle from its atlas.
// Rectangles outside the texture are clipped to the texture bounds. The
// visible part is offset inside the full requested rectangle so that clipping
// does not move the remaining pixels relative to the sprite transform.
func drawImageWithWrap(screen *ebiten.Image, spriteRender *c.SpriteRender) {
	sprite := spriteRender.SpriteSheet.Sprites[spriteRender.SpriteNumber]
	texture := spriteRender.SpriteSheet.Texture
	source, offset, ok := clipSpriteRectangle(sprite, texture.Image.Bounds())
	if !ok {
		return
	}

	op := spriteRender.Options
	translateClippedRegion(&op.GeoM, offset)

	subImage := texture.Image.SubImage(source).(*ebiten.Image)
	screen.DrawImage(subImage, &op)
}

// clipSpriteRectangle returns the intersection of the requested sprite
// rectangle with the texture bounds and the position of that intersection
// relative to the requested rectangle's origin.
func clipSpriteRectangle(sprite c.Sprite, textureBounds image.Rectangle) (image.Rectangle, image.Point, bool) {
	requested := image.Rect(sprite.X, sprite.Y, sprite.X+sprite.Width, sprite.Y+sprite.Height)
	source := requested.Intersect(textureBounds)
	if source.Empty() {
		return image.Rectangle{}, image.Point{}, false
	}

	return source, source.Min.Sub(requested.Min), true
}

// translateClippedRegion places a clipped source region at its offset within
// the complete sprite. The offset is transformed by the geometry matrix's
// scale and rotation so the alignment remains correct for transformed sprites.
func translateClippedRegion(geometry *ebiten.GeoM, offset image.Point) {
	if offset.X == 0 && offset.Y == 0 {
		return
	}

	a := geometry.Element(0, 0)
	b := geometry.Element(0, 1)
	c := geometry.Element(1, 0)
	d := geometry.Element(1, 1)

	geometry.SetElement(0, 2, geometry.Element(0, 2)+a*float64(offset.X)+b*float64(offset.Y))
	geometry.SetElement(1, 2, geometry.Element(1, 2)+c*float64(offset.X)+d*float64(offset.Y))
}
