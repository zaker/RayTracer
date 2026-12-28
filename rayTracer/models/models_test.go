package models

import (
	"math"
	"testing"
)

func TestPlaneAndPolygonIntersection(t *testing.T) {
	ray := Ray{Start: Point{0, 0, -5}, Dir: Vector{0, 0, 1}}

	plane := Plane{Pos: Point{0, 0, 0}, Normal: Vector{0, 0, 1}, Material: 0}
	hit, distance, normal := plane.Hit(ray, 100)
	if !hit || math.Abs(distance-5) > 1e-9 || normal != (Vector{0, 0, 1}) {
		t.Fatalf("plane hit = (%v, %v, %+v), want (true, 5, +Z)", hit, distance, normal)
	}

	polygon := Polygon{
		Vertices: []Point{{-1, -1, 0}, {1, -1, 0}, {1, 1, 0}, {-1, 1, 0}},
		Material: 0,
	}
	hit, distance, normal = polygon.Hit(ray, 100)
	if !hit || math.Abs(distance-5) > 1e-9 || normal.Z <= 0 {
		t.Fatalf("polygon hit = (%v, %v, %+v), want (true, 5, +Z)", hit, distance, normal)
	}

	miss := Ray{Start: Point{2, 0, -5}, Dir: Vector{0, 0, 1}}
	hit, _, _ = polygon.Hit(miss, 100)
	if hit {
		t.Fatal("polygon incorrectly intersected a ray outside its vertices")
	}
}
