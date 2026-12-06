package exam

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"io"
	"math"
	"os"
)

// The sheets carry four targets, at 10 mm of the edges of an A4 page, with one
// to four small dots saying which corner it is (see the course template).
const (
	pageWidth, pageHeight = 595.276, 841.89 // points
	markInset             = 10 / 25.4 * 72
	scanDPI               = 200
	maxSide               = 2400 // larger photos are shrunk
)

type point struct{ x, y float64 }

type blob struct {
	point
	w, h, area int
	pixels     []int32
}

// load decodes a JPEG or PNG as gray.
func load(r io.Reader) (*image.Gray, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	conf, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("image illisible : envoie un JPEG ou un PNG")
	}
	if conf.Width*conf.Height > 80<<20 {
		return nil, errors.New("image trop grande")
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	g := image.NewGray(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(g, g.Bounds(), src, b.Min, draw.Src)
	return shrink(g, (max(b.Dx(), b.Dy())+maxSide-1)/maxSide), nil
}

func loadFile(file string) (*image.Gray, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return load(f)
}

func saveJPEG(file string, img image.Image) error {
	f, err := os.Create(file)
	if err != nil {
		return err
	}
	return errors.Join(jpeg.Encode(f, img, &jpeg.Options{Quality: 90}), f.Close())
}

// shrink averages blocks of n by n pixels.
func shrink(g *image.Gray, n int) *image.Gray {
	if n <= 1 {
		return g
	}
	out := image.NewGray(image.Rect(0, 0, g.Rect.Dx()/n, g.Rect.Dy()/n))
	for y := range out.Rect.Dy() {
		for x := range out.Rect.Dx() {
			sum := 0
			for j := range n {
				for i := range n {
					sum += int(g.Pix[(y*n+j)*g.Stride+x*n+i])
				}
			}
			out.Pix[y*out.Stride+x] = uint8(sum / (n * n))
		}
	}
	return out
}

// binarize marks the pixels darker than their surroundings, so that a shadow
// on a photo does not matter.
func binarize(g *image.Gray) []bool {
	w, h := g.Rect.Dx(), g.Rect.Dy()
	sums := make([]int, (w+1)*(h+1))
	for y := range h {
		row := 0
		for x := range w {
			row += int(g.Pix[y*g.Stride+x])
			sums[(y+1)*(w+1)+x+1] = sums[y*(w+1)+x+1] + row
		}
	}
	r := max(w, h) / 32
	dark := make([]bool, w*h)
	for y := range h {
		y0, y1 := max(0, y-r), min(h, y+r+1)
		for x := range w {
			x0, x1 := max(0, x-r), min(w, x+r+1)
			sum := sums[y1*(w+1)+x1] - sums[y0*(w+1)+x1] - sums[y1*(w+1)+x0] + sums[y0*(w+1)+x0]
			dark[y*w+x] = int(g.Pix[y*g.Stride+x])*(x1-x0)*(y1-y0)*100 < sum*75
		}
	}
	return dark
}

// blobs are the 8-connected dark components no wider than limit.
func blobs(dark []bool, w, h, limit int) []blob {
	seen := make([]bool, len(dark))
	var out []blob
	var stack, pixels []int32
	for start := range dark {
		if !dark[start] || seen[start] {
			continue
		}
		stack, pixels = append(stack[:0], int32(start)), pixels[:0]
		seen[start] = true
		x0, x1, y0, y1, sx, sy := w, 0, h, 0, 0, 0
		for len(stack) > 0 {
			p := int(stack[len(stack)-1])
			stack = stack[:len(stack)-1]
			pixels = append(pixels, int32(p))
			x, y := p%w, p/w
			x0, x1, y0, y1, sx, sy = min(x0, x), max(x1, x), min(y0, y), max(y1, y), sx+x, sy+y
			for j := max(0, y-1); j <= min(h-1, y+1); j++ {
				for i := max(0, x-1); i <= min(w-1, x+1); i++ {
					if q := j*w + i; dark[q] && !seen[q] {
						seen[q] = true
						stack = append(stack, int32(q))
					}
				}
			}
		}
		bw, bh, n := x1-x0+1, y1-y0+1, len(pixels)
		if bw <= limit && bh <= limit && n >= 6 {
			out = append(out, blob{point{float64(sx) / float64(n), float64(sy) / float64(n)}, bw, bh, n, append([]int32(nil), pixels...)})
		}
	}
	return out
}

// target reports whether a blob has the checkerboard of a mark: two opposite
// quadrants of the outer ring dark, the inner ones the other way round.
func target(b blob, dark []bool, w, h int) bool {
	fill := float64(b.area) / float64(b.w*b.h)
	ratio := float64(b.w) / float64(b.h)
	if fill < 0.15 || fill > 0.7 || ratio < 0.65 || ratio > 1.5 {
		return false
	}
	d := float64(b.w+b.h) / 2
	at := func(dx, dy float64) bool {
		x, y := int(math.Round(b.x+dx)), int(math.Round(b.y+dy))
		return x >= 0 && y >= 0 && x < w && y < h && dark[y*w+x]
	}
	outer, inner := 0.27*d, 0.10*d
	a, c := at(outer, -outer), at(outer, outer)
	return a != c && at(-outer, outer) == a && at(-outer, -outer) == c &&
		at(inner, -inner) == c && at(-inner, inner) == c && at(inner, inner) == a && at(-inner, -inner) == a
}

// corner counts the dots in a row beside a mark.
func corner(mark blob, all []blob) int {
	d := float64(mark.w+mark.h) / 2
	var near []point
	for _, b := range all {
		size := float64(max(b.w, b.h)) / d
		dx, dy := b.x-mark.x, b.y-mark.y
		dist := math.Hypot(dx, dy) / d
		if size > 0.08 && size < 0.3 && float64(b.area) > 0.5*float64(b.w*b.h) && dist > 0.65 && dist < 2 {
			near = append(near, point{dx, dy})
		}
	}
	best := 0
	for _, dir := range near {
		n := 0
		for _, p := range near {
			along := p.x*dir.x+p.y*dir.y > 0
			if along && math.Abs(p.x*dir.y-p.y*dir.x)/math.Hypot(dir.x, dir.y) < 0.15*d {
				n++
			}
		}
		best = max(best, n)
	}
	return best
}

// marks finds the centres of the four targets, in the order of their corners:
// top left, top right, bottom left, bottom right.
func marks(g *image.Gray) ([4]point, error) {
	var found [4]point
	w, h := g.Rect.Dx(), g.Rect.Dy()
	side := max(w, h)
	dark := binarize(g)
	all := blobs(dark, w, h, side/12)
	var size [4]int
	for _, b := range all {
		if min(b.w, b.h) < side/150 || !target(b, dark, w, h) {
			continue
		}
		if n := corner(b, all); n >= 1 && n <= 4 && b.area > size[n-1] {
			found[n-1], size[n-1] = b.point, b.area
		}
	}
	var missing []int
	for i, s := range size {
		if s == 0 {
			missing = append(missing, i+1)
		}
	}
	if missing != nil {
		return found, fmt.Errorf("cibles introuvables (coins %v) : toute la feuille doit être visible, à plat, nette", missing)
	}
	return found, nil
}

// homography maps the points of from to those of to.
func homography(from, to [4]point) ([8]float64, error) {
	var m [8][9]float64
	for i := range 4 {
		X, Y, x, y := from[i].x, from[i].y, to[i].x, to[i].y
		m[2*i] = [9]float64{X, Y, 1, 0, 0, 0, -x * X, -x * Y, x}
		m[2*i+1] = [9]float64{0, 0, 0, X, Y, 1, -y * X, -y * Y, y}
	}
	var out [8]float64
	for col := range 8 {
		pivot := col
		for r := col + 1; r < 8; r++ {
			if math.Abs(m[r][col]) > math.Abs(m[pivot][col]) {
				pivot = r
			}
		}
		if math.Abs(m[pivot][col]) < 1e-9 {
			return out, errors.New("cibles mal placées")
		}
		m[col], m[pivot] = m[pivot], m[col]
		for r := range 8 {
			if r != col {
				f := m[r][col] / m[col][col]
				for c := col; c < 9; c++ {
					m[r][c] -= f * m[col][c]
				}
			}
		}
	}
	for i := range 8 {
		out[i] = m[i][8] / m[i][i]
	}
	return out, nil
}

// rectify turns a scan or a photo of a sheet into the flat page, whatever side
// it was taken from.
func rectify(g *image.Gray) (*image.Gray, error) {
	found, err := marks(g)
	if err != nil {
		return nil, err
	}
	const k = scanDPI / 72.0
	wp, hp, m := int(math.Round(pageWidth*k)), int(math.Round(pageHeight*k)), markInset*k
	flat := [4]point{{m, m}, {float64(wp) - m, m}, {m, float64(hp) - m}, {float64(wp) - m, float64(hp) - m}}
	c, err := homography(flat, found)
	if err != nil {
		return nil, err
	}
	w, h := g.Rect.Dx(), g.Rect.Dy()
	out := image.NewGray(image.Rect(0, 0, wp, hp))
	for Y := range hp {
		for X := range wp {
			X0, Y0 := float64(X), float64(Y)
			den := c[6]*X0 + c[7]*Y0 + 1
			x, y := (c[0]*X0+c[1]*Y0+c[2])/den, (c[3]*X0+c[4]*Y0+c[5])/den
			v := uint8(255)
			if x >= 0 && y >= 0 && x < float64(w-1) && y < float64(h-1) {
				i, j := int(x), int(y)
				fx, fy := x-float64(i), y-float64(j)
				p := g.Pix[j*g.Stride+i:]
				q := g.Pix[(j+1)*g.Stride+i:]
				v = uint8((float64(p[0])*(1-fx)+float64(p[1])*fx)*(1-fy) + (float64(q[0])*(1-fx)+float64(q[1])*fx)*fy + 0.5)
			}
			out.SetGray(X, Y, color.Gray{v})
		}
	}
	return out, nil
}

// signature is a page seen small, dark where it is darker than around, with
// zero mean and unit norm: two signatures compare by their scalar product.
func signature(g *image.Gray) []float64 {
	const w, h = 150, 212
	var small [w * h]float64
	gw, gh := g.Rect.Dx(), g.Rect.Dy()
	dark := binarize(g)
	for y := range gh {
		for x := range gw {
			if dark[y*gw+x] {
				small[y*h/gh*w+x*w/gw] += float64(w*h) / float64(gw*gh)
			}
		}
	}
	out := make([]float64, w*h)
	mean := 0.0
	for y := range h {
		for x := range w {
			sum, n := 0.0, 0
			for j := max(0, y-1); j <= min(h-1, y+1); j++ {
				for i := max(0, x-1); i <= min(w-1, x+1); i++ {
					sum, n = sum+small[j*w+i], n+1
				}
			}
			out[y*w+x] = sum / float64(n)
			mean += out[y*w+x] / float64(w*h)
		}
	}
	norm := 0.0
	for i := range out {
		out[i] -= mean
		norm += out[i] * out[i]
	}
	if norm = math.Sqrt(norm); norm > 0 {
		for i := range out {
			out[i] /= norm
		}
	}
	return out
}

// matchPage returns the index of the reference page a flat scan looks the most
// like.
func matchPage(flat *image.Gray, refs []*image.Gray) int {
	s := signature(flat)
	best, score := 0, math.Inf(-1)
	for i, ref := range refs {
		dot := 0.0
		for j, v := range signature(ref) {
			dot += v * s[j]
		}
		if dot > score {
			best, score = i, dot
		}
	}
	return best
}

// Box is where a question is answered, in points on its page, and what it is
// worth.
type Box struct {
	Page   int     `json:"page"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	W      float64 `json:"w"`
	H      float64 `json:"h"`
	Points float64 `json:"points"`
	Node   string  `json:"node"`
}

type part struct {
	page   int
	y0, y1 float64
}

// parts splits a box broken over pages, between the margins of the template.
func (b Box) parts() []part {
	const margin, line = 85.04, 0.6 / 2.54 * 72 // 3 cm margins, lines of dots never cut in two
	var out []part
	page, y, h := b.Page, b.Y, b.H
	for h > 0.5 && len(out) < 8 {
		take := min(h, math.Floor((pageHeight-margin-y)/line+0.01)*line)
		if take > 0.5 {
			out = append(out, part{page, y, y + take})
			h -= take
		}
		page, y = page+1, margin
	}
	return out
}

// crop cuts a part of a box out of a flat page.
func crop(flat *image.Gray, b Box, p part) image.Image {
	const k, pad = scanDPI / 72.0, 14
	return flat.SubImage(image.Rect(int((b.X-pad)*k), int((p.y0-pad)*k), int((b.X+b.W+pad)*k), int((p.y1+pad)*k)))
}
