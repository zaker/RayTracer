package rayTracer

import (
	"math"
	"sort"
	"sync"
)

type Poly struct {
	a, b, c, fDistance, fDeltaFInvSquare float64
}

type polynoms []*Poly

func (p polynoms) Len() int           { return len(p) }
func (p polynoms) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }
func (p polynoms) Less(i, j int) bool { return p[i].fDistance < p[j].fDistance }

type ZoneTab struct {
	fCoef            float64
	fDeltaFInvSquare float64
	fGamma           float64
	fBeta            float64
}

var zoneTab = []ZoneTab{
	{10.0, 0, 0, 0},
	{5.0, 0, 0, 0},
	{3.33333, 0, 0, 0},
	{2.5, 0, 0, 0},
	{2.0, 0, 0, 0},
	{1.66667, 0, 0, 0},
	{1.42857, 0, 0, 0},
	{1.25, 0, 0, 0},
	{1.1111, 0, 0, 0},
	{1.0, 0, 0, 0},
}

const zoneNumber = 10

var blobZonesOnce sync.Once

func InitBlobZones() {
	blobZonesOnce.Do(func() {
		lastGamma, lastBeta, lastInvSquare := 0.0, 0.0, 0.0
		for i := range zoneNumber - 1 {
			invSquare := 1 / zoneTab[i+1].fCoef
			zoneTab[i].fDeltaFInvSquare = invSquare - lastInvSquare
			// Store changes in the piecewise-linear approximation of 1/r^2.
			gamma := (lastInvSquare - invSquare) / (zoneTab[i].fCoef - zoneTab[i+1].fCoef)
			zoneTab[i].fGamma = gamma - lastGamma
			zoneTab[i].fBeta = invSquare - gamma*zoneTab[i+1].fCoef - lastBeta
			lastGamma = gamma
			lastBeta += zoneTab[i].fBeta
			lastInvSquare = invSquare
		}
		zoneTab[zoneNumber-1].fGamma = 0
		zoneTab[zoneNumber-1].fBeta = 0
	})
}

func (b *Blob) isBlobIntersected(r Ray, t float64) (bool, float64) {
	InitBlobZones()
	rSquare := b.Size * b.Size
	directionSquare := r.Dir.MulV(r.Dir)
	if rSquare == 0 || directionSquare == 0 {
		return false, t
	}
	rInvSquare := b.invSizeSquare
	if rInvSquare == 0 {
		rInvSquare = 1 / rSquare
	}

	events := make(polynoms, 0, len(b.Centers)*2*(zoneNumber-1))
	for _, center := range b.Centers {
		offset := r.Start.SubP(center)
		a := directionSquare
		bb := 2 * r.Dir.MulV(offset)
		c := offset.MulV(offset)
		for j := 0; j < zoneNumber-1; j++ {
			zone := zoneTab[j]
			discriminant := bb*bb - 4*a*(c-zone.fCoef*rSquare)
			if discriminant < 0 {
				break
			}
			root := math.Sqrt(discriminant)
			enter := &Poly{
				a:         zone.fGamma * a * rInvSquare,
				b:         zone.fGamma * bb * rInvSquare,
				c:         zone.fGamma*c*rInvSquare + zone.fBeta,
				fDistance: (-bb - root) / (2 * a),
			}
			exit := &Poly{
				a:         -enter.a,
				b:         -enter.b,
				c:         -enter.c,
				fDistance: (-bb + root) / (2 * a),
			}
			events = append(events, enter, exit)
		}
	}
	sort.Sort(events)

	// Each event changes the field polynomial for the interval AFTER it.
	a, bb, c := 0.0, 0.0, 0.0
	for i := 0; i < len(events); {
		start := events[i].fDistance
		for i < len(events) && events[i].fDistance == start {
			a += events[i].a
			bb += events[i].b
			c += events[i].c
			i++
		}
		if i == len(events) || start >= t {
			break
		}
		end := events[i].fDistance
		if end <= 0.01 {
			continue
		}

		roots := [2]float64{math.Inf(1), math.Inf(1)}
		if a == 0 {
			if bb != 0 {
				roots[0] = (1 - c) / bb
			}
		} else {
			discriminant := bb*bb - 4*a*(c-1)
			if discriminant < 0 {
				continue
			}
			root := math.Sqrt(discriminant)
			roots[0] = (-bb - root) / (2 * a)
			roots[1] = (-bb + root) / (2 * a)
			if roots[0] > roots[1] {
				roots[0], roots[1] = roots[1], roots[0]
			}
		}
		for _, distance := range roots {
			if distance > 0.01 && distance >= start && distance <= end && distance < t {
				return true, distance
			}
		}
	}
	return false, t
}

func (b *Blob) BlobInterpolation(pos Point) Vector {
	gradient := Vector{}
	rSquare := b.Size * b.Size
	for _, center := range b.Centers {
		normal := pos.SubP(center)
		distSquare := normal.MulV(normal)
		if distSquare <= 0.001 {
			continue
		}
		normal = normal.MulC(rSquare / (distSquare * distSquare))
		gradient.AddEq(normal)
	}
	return gradient
}
