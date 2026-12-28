package models

import "math"

type Ray struct {
	Start Point
	Dir   Vector
}

type Sphere struct {
	Center   []float64 `json:"Center,omitempty"`
	Pos      Point     `json:"Pos,omitempty"`
	Size     int       `json:"Size"`
	Material int       `json:"Material"`
}

func (s *Sphere) Hit(r Ray, t float64) (bool, float64) {
	if s == nil {
		return false, t
	}
	dist := s.Pos.Sub(Vector{r.Start.X, r.Start.Y, r.Start.Z})
	b := r.Dir.MulV(dist)
	d := b*b - dist.MulV(dist) + float64(s.Size*s.Size)
	if d < 0 {
		return false, t
	}
	t0 := b - math.Sqrt(d)
	t1 := b + math.Sqrt(d)
	hit := false
	if t0 > 0.1 && t0 < t {
		t, hit = t0, true
	}
	if t1 > 0.1 && t1 < t {
		t, hit = t1, true
	}
	return hit, t
}

type Blob struct {
	Centers       []Point `json:"Centers"`
	invSizeSquare float64
	Size          float64 `json:"Size"`
	Material      int     `json:"Material"`
}

type Plane struct {
	Point    Point     `json:"Point,omitempty"`
	Pos      Point     `json:"Pos,omitempty"`
	Position []float64 `json:"Position,omitempty"`
	Normal   Vector    `json:"Normal"`
	Distance float64   `json:"Distance,omitempty"`
	Material int       `json:"Material"`
}

func (p *Plane) Hit(r Ray, t float64) (bool, float64, Vector) {
	if p == nil {
		return false, t, Vector{}
	}
	origin := p.Point
	if p.Pos != (Point{}) {
		origin = p.Pos
	} else if len(p.Position) == 3 {
		origin = Point{p.Position[0], p.Position[1], p.Position[2]}
	}
	normal := p.Normal
	length := math.Sqrt(normal.MulV(normal))
	if length == 0 {
		normal = Vector{0, 1, 0}
	} else {
		normal = normal.MulC(1 / length)
	}
	denominator := normal.MulV(r.Dir)
	if math.Abs(denominator) < 1e-9 {
		return false, t, normal
	}
	difference := origin.Sub(Vector{r.Start.X, r.Start.Y, r.Start.Z})
	distance := difference.MulV(normal) / denominator
	if distance > 0.1 && distance < t {
		return true, distance, normal
	}
	return false, t, normal
}

type Polygon struct {
	Vertices []Point `json:"Vertices,omitempty"`
	Points   []Point `json:"Points,omitempty"`
	A        Point   `json:"A,omitempty"`
	B        Point   `json:"B,omitempty"`
	C        Point   `json:"C,omitempty"`
	Normal   Vector  `json:"Normal,omitempty"`
	Material int     `json:"Material"`
}

func (poly *Polygon) VertexList() []Point {
	if poly == nil {
		return nil
	}
	if len(poly.Vertices) > 0 {
		return poly.Vertices
	}
	if len(poly.Points) > 0 {
		return poly.Points
	}
	if poly.A != (Point{}) || poly.B != (Point{}) || poly.C != (Point{}) {
		return []Point{poly.A, poly.B, poly.C}
	}
	return nil
}

func (poly *Polygon) Hit(r Ray, t float64) (bool, float64, Vector) {
	vertices := poly.VertexList()
	if poly == nil || len(vertices) < 3 {
		return false, t, Vector{}
	}
	a, b, c := vertices[0], vertices[1], vertices[2]
	ab := b.SubP(a)
	ac := c.SubP(a)
	normal := ab.Cross(ac)
	if poly.Normal.MulV(poly.Normal) > 0 {
		normal = poly.Normal
	}
	length := math.Sqrt(normal.MulV(normal))
	if length == 0 {
		return false, t, normal
	}
	normal = normal.MulC(1 / length)
	denominator := normal.MulV(r.Dir)
	if math.Abs(denominator) < 1e-9 {
		return false, t, normal
	}
	distance := a.Sub(Vector{r.Start.X, r.Start.Y, r.Start.Z}).MulV(normal) / denominator
	if distance <= 0.1 || distance >= t {
		return false, t, normal
	}
	hit := r.Start.Add(r.Dir.MulC(distance))

	inside := false
	for i, j := 0, len(vertices)-1; i < len(vertices); j, i = i, i+1 {
		pi, pj := vertices[i], vertices[j]
		if (pi.Y > hit.Y) != (pj.Y > hit.Y) &&
			hit.X < (pj.X-pi.X)*(hit.Y-pi.Y)/(pj.Y-pi.Y)+pi.X {
			inside = !inside
		}
	}
	// If the polygon is parallel to the X/Y plane, use X/Z or Y/Z.
	if len(vertices) >= 3 {
		maxAxis := 0
		maxAbs := math.Abs(normal.X)
		if math.Abs(normal.Y) > maxAbs {
			maxAxis, maxAbs = 1, math.Abs(normal.Y)
		}
		if math.Abs(normal.Z) > maxAbs {
			maxAxis = 2
		}
		inside = true
		for i := 0; i < len(vertices); i++ {
			j := (i + 1) % len(vertices)
			var edge, hp Vector
			switch maxAxis {
			case 0:
				edge = Vector{vertices[j].Z - vertices[i].Z, vertices[j].Y - vertices[i].Y, 0}
				hp = Vector{hit.Z - vertices[i].Z, hit.Y - vertices[i].Y, 0}
			case 1:
				edge = Vector{vertices[j].X - vertices[i].X, vertices[j].Z - vertices[i].Z, 0}
				hp = Vector{hit.X - vertices[i].X, hit.Z - vertices[i].Z, 0}
			default:
				edge = Vector{vertices[j].X - vertices[i].X, vertices[j].Y - vertices[i].Y, 0}
				hp = Vector{hit.X - vertices[i].X, hit.Y - vertices[i].Y, 0}
			}
			if edge.X*hp.Y-edge.Y*hp.X < 0 {
				inside = false
				break
			}
		}
	}
	if inside {
		return true, distance, normal
	}
	return false, t, normal
}
