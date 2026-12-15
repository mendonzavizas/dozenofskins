package styled

import (
	"image"
	"image/color"
	"math"

	"github.com/overtheskins/overtheskins/internal/imgutil"
	"github.com/overtheskins/overtheskins/internal/skin"
	"github.com/overtheskins/overtheskins/internal/skintype"
)

func init() { skintype.Register(sideways{}) }

// ---- mini (sideways): the drops figure with a body drawn at one cell per skin pixel ----
// Same three-quarter head as drops, but the body keeps the pixel size of the mini body.

const (
	sidewaysW      = 28
	sidewaysH      = 46
	sidewaysFigure = 0.88
)

type sideways struct{}

func (sideways) Name() string     { return "minisideways" }
func (sideways) DefaultSize() int { return 128 }
func (sideways) Prepare(p skintype.Params) (skintype.RenderFunc, error) {
	back, mirrorLeft, o, err := prepare(p)
	if err != nil {
		return nil, err
	}
	return func(s *skin.Skin, slim bool, size int) *image.NRGBA {
		out := renderSideways(s, size, slim, o, back)
		// Drops is drawn facing the other way, so its flip is inverted.
		if !mirrorLeft {
			out = imgutil.FlipH(out)
		}
		return out
	}, nil
}

func renderSideways(s *skin.Skin, size int, slim bool, opt skintype.Layers, back bool) *image.NRGBA {
	// The grid has k x k sub-cells per cell, sampled from the k x k HD blocks of the
	// skin, so HD detail survives. For k=1 this is the plain 28x32 grid.
	k := s.K
	gw, gh := sidewaysW*k, sidewaysH*k
	legacy := s.Legacy()
	g := make([]color.NRGBA, gw*gh)
	px := func(x, y int) color.NRGBA { return s.Image.NRGBAAt(x, y) }
	set := func(x, y int, c color.NRGBA) {
		if x >= 0 && y >= 0 && x < gw && y < gh {
			g[y*gw+x] = c
		}
	}
	get := func(x, y int) color.NRGBA { return g[y*gw+x] }

	// avg is the alpha-weighted mean of the source block [x0,x1) x [y0,y1), like the mini body.
	// Where drops shrinks a part (torso and limbs are squeezed vertically) it blends the rows
	// it skips instead of picking one, so the body keeps its detail.
	avg := func(x0, y0, x1, y1 int) color.NRGBA {
		var r, gg, b, a, n int
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				p := px(x, y)
				r += int(p.R) * int(p.A)
				gg += int(p.G) * int(p.A)
				b += int(p.B) * int(p.A)
				a += int(p.A)
				n++
			}
		}
		if a == 0 {
			return color.NRGBA{}
		}
		return color.NRGBA{uint8(r / a), uint8(gg / a), uint8(b / a), uint8(a / n)}
	}
	// Coordinates are in vanilla cells and vanilla skin pixels; k scales them to sub-cells.
	fill := func(c0, r0, c1, r1, sx0, sy0, sx1, sy1 int, factor float64, flip, overlay bool) {
		dw, dh, sw, sh := c1-c0, r1-r0, sx1-sx0, sy1-sy0
		for dy := 0; dy < dh*k; dy++ {
			y0 := sy0*k + dy*sh/dh
			y1 := max(y0+1, sy0*k+((dy+1)*sh+dh-1)/dh)
			for dx := 0; dx < dw*k; dx++ {
				sd := dx
				if flip {
					sd = dw*k - 1 - dx
				}
				x0 := sx0*k + sd*sw/dw
				x1 := max(x0+1, sx0*k+((sd+1)*sw+dw-1)/dw)
				p := avg(x0, y0, x1, y1)
				if overlay && p.A == 0 {
					continue
				}
				set(c0*k+dx, r0*k+dy, shade(p, factor))
			}
		}
	}
	fillFace := func(c0, r0, c1, r1, sx0, sy0, sy1 int, overlay bool) {
		widths := [8]int{2, 2, 2, 1, 1, 2, 2, 2}
		dh, sh := r1-r0, sy1-sy0
		cum := 0
		for i := 0; i < 8; i++ {
			w := widths[i]
			for sub := 0; sub < w*k; sub++ {
				sx := (sx0+i)*k + sub/w
				for dy := 0; dy < dh*k; dy++ {
					p := px(sx, sy0*k+dy*sh/dh)
					if overlay && p.A == 0 {
						continue
					}
					set(c0*k+cum*k+sub, r0*k+dy, p)
				}
			}
			cum += w
		}
	}
	edge := func(c0, r0, c1, r1 int) {
		const f = 0.7
		for t := 0; t < k; t++ {
			for x := c0 * k; x < c1*k; x++ {
				set(x, r0*k+t, shade(get(x, r0*k+t), f))
				set(x, r1*k-1-t, shade(get(x, r1*k-1-t), f))
			}
			for y := (r0 + 1) * k; y < (r1-1)*k; y++ {
				set(c0*k+t, y, shade(get(c0*k+t, y), f))
				set(c1*k-1-t, y, shade(get(c1*k-1-t, y), f))
			}
		}
	}

	aw := 4
	if slim {
		aw = 3
	}
	pick := func(cond bool, a, b int) int {
		if cond {
			return a
		}
		return b
	}
	rArmX := pick(back, 40+8+aw, 44)
	lArmX := pick(back, 32+8+aw, 36)
	lSleeveX := pick(back, 48+8+aw, 52)
	rLegX := pick(back, 12, 4)
	lLegX := pick(back, 28, 20)
	lPantsX := pick(back, 12, 4)
	torsoX := pick(back, 32, 20)
	faceX := pick(back, 24, 8)
	hatFaceX := pick(back, 56, 40)
	sideX := pick(back, 0, 16)
	hatSideX := pick(back, 32, 48)

	// The body keeps the proportions of the mini style: half the head's resolution, one cell per
	// skin pixel, so it is no longer squeezed. The head stays at two cells per pixel.
	const (
		top    = 21 // first body row
		torso  = 12
		legTop = top + torso
		legEnd = legTop + 12
		tx0    = 9 // torso columns tx0..tx0+8
	)
	limb := func(c0, r0, sx, sy int, flip, overlay bool) { // 12 rows tall, fw columns wide
		fill(c0, r0, c0+aw, r0+12, sx, sy, sx+aw, sy+12, 1, flip, overlay)
	}
	leg := func(c0, sx, sy int, flip, overlay bool) {
		fill(c0, legTop, c0+4, legEnd, sx, sy, sx+4, sy+12, 1, flip, overlay)
	}
	// Screen-left and screen-right slots. From the front the player's right side is on the left.
	armL, armR := tx0-aw, tx0+8
	legL, legR := tx0, tx0+4

	// Base layer
	fillFace(2, 5, 16, 21, faceX, 8, 16, false)
	fill(16, 5, 24, 21, sideX, 8, sideX+8, 16, 0.78, false, false)
	fill(tx0, top, tx0+8, top+torso, torsoX, 20, torsoX+8, 32, 1, false, false)
	if !back {
		limb(armL, top, rArmX, 20, false, false)
		if legacy {
			limb(armR, top, rArmX, 20, true, false)
		} else {
			limb(armR, top, lArmX, 52, false, false)
		}
		leg(legL, rLegX, 20, false, false)
		if legacy {
			leg(legR, rLegX, 20, true, false)
		} else {
			leg(legR, lLegX, 52, false, false)
		}
	} else {
		if legacy {
			limb(armL, top, rArmX, 20, true, false)
			leg(legL, rLegX, 20, true, false)
		} else {
			limb(armL, top, lArmX, 52, false, false)
			leg(legL, lLegX, 52, false, false)
		}
		limb(armR, top, rArmX, 20, false, false)
		leg(legR, rLegX, 20, false, false)
	}

	edge(2, 5, 16, 21)
	edge(16, 5, 24, 21)
	edge(armL, top, armL+aw, top+12)
	edge(armR, top, armR+aw, top+12)
	edge(legL, legTop, legL+4, legEnd)
	edge(legR, legTop, legR+4, legEnd)

	// Second layers
	if opt.Hat && !s.HatFullyOpaque() {
		fillFace(2, 5, 16, 21, hatFaceX, 8, 16, true)
		fill(16, 5, 24, 21, hatSideX, 8, hatSideX+8, 16, 0.78, false, true)
	}
	if opt.Jacket {
		fill(tx0, top, tx0+8, top+torso, torsoX, 36, torsoX+8, 48, 1, false, true)
	}
	rSleeve := func(c0 int) {
		if opt.RightSleeve {
			limb(c0, top, rArmX, 36, false, true)
		}
	}
	lSleeve := func(c0 int) {
		if !opt.LeftSleeve {
			return
		}
		if legacy {
			limb(c0, top, rArmX, 36, true, true)
		} else {
			limb(c0, top, lSleeveX, 52, false, true)
		}
	}
	rPants := func(c0 int) {
		if opt.RightPants {
			leg(c0, rLegX, 36, false, true)
		}
	}
	lPants := func(c0 int) {
		if !opt.LeftPants {
			return
		}
		if legacy {
			leg(c0, rLegX, 36, true, true)
		} else {
			leg(c0, lPantsX, 52, false, true)
		}
	}
	if !back {
		rSleeve(armL)
		lSleeve(armR)
		rPants(legL)
		lPants(legR)
	} else {
		lSleeve(armL)
		rSleeve(armR)
		lPants(legL)
		rPants(legR)
	}

	scale := float64(size) * sidewaysFigure / float64(gh)
	startX, startY := (float64(size)-float64(gw)*scale)/2, (float64(size)-float64(gh)*scale)/2
	img := imgutil.New(size, size)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			gx := int(math.Floor((float64(x) + 0.5 - startX) / scale))
			gy := int(math.Floor((float64(y) + 0.5 - startY) / scale))
			if gx >= 0 && gy >= 0 && gx < gw && gy < gh {
				img.SetNRGBA(x, y, g[gy*gw+gx])
			}
		}
	}
	return img
}
