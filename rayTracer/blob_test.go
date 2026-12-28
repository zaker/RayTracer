package rayTracer

import (
	"image"
	"math"
	"path/filepath"
	"testing"
)

func TestBlobIntersection(t *testing.T) {
	blob := Blob{Centers: []Point{{0, 0, 0}}, Size: 1}
	tests := []struct {
		name         string
		ray          Ray
		limit        float64
		wantHit      bool
		wantDistance float64
	}{
		{"front surface", Ray{Start: Point{0, 0, -5}, Dir: Vector{0, 0, 1}}, 100, true, 4},
		{"back surface", Ray{Start: Point{0, 0, 5}, Dir: Vector{0, 0, -1}}, 100, true, 4},
		{"inside exit", Ray{Dir: Vector{0, 0, 1}}, 100, true, 1},
		{"miss", Ray{Start: Point{4, 0, -5}, Dir: Vector{0, 0, 1}}, 100, false, 100},
		{"closer object", Ray{Start: Point{0, 0, -5}, Dir: Vector{0, 0, 1}}, 3, false, 3},
		{"scaled direction", Ray{Start: Point{0, 0, -5}, Dir: Vector{0, 0, 2}}, 100, true, 2},
		{"zero direction", Ray{Start: Point{0, 0, -5}}, 100, false, 100},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			hit, distance := blob.isBlobIntersected(test.ray, test.limit)
			if hit != test.wantHit || math.Abs(distance-test.wantDistance) > 1e-6 {
				t.Fatalf("intersection = (%v, %v), want (%v, %v)", hit, distance, test.wantHit, test.wantDistance)
			}
		})
	}
}

func TestBlobIntersectionMultipleCenters(t *testing.T) {
	ray := Ray{Start: Point{0, 0, -5}, Dir: Vector{0, 0, 1}}
	for _, centers := range [][]Point{
		{{0, 0, 0}, {0, 0, 10}},
		{{0, 0, 10}, {0, 0, 0}},
	} {
		blob := Blob{Centers: centers, Size: 1}
		hit, distance := blob.isBlobIntersected(ray, 100)
		if !hit || math.Abs(distance-4) > 1e-6 {
			t.Fatalf("centers %v: intersection = (%v, %v), want nearest surface at 4", centers, hit, distance)
		}
	}
	blob := Blob{Centers: []Point{{0, 0, 0}, {0, 0, 0}}, Size: 1}
	hit, distance := blob.isBlobIntersected(ray, 100)
	want := 5 - math.Sqrt(2)
	if !hit || math.Abs(distance-want) > 1e-4 {
		t.Fatalf("overlapping centers: intersection = (%v, %v), want surface at %v", hit, distance, want)
	}
}

func TestSphereInFrontOfBlob(t *testing.T) {
	scene := &Scene{
		Materials: []Material{
			{Color: ColorV{Red: 1}, Specular: []float64{0, 0, 0}},
			{Color: ColorV{Green: 1}, Specular: []float64{0, 0, 0}},
		},
		Spheres: []Sphere{{Pos: Point{0, 0, -3}, Size: 1, Material: 0}},
		Blobs:   []Blob{{Centers: []Point{{0, 0, 0}}, Size: 1, Material: 1}},
		Lights: []Light{{
			Pos: Point{0, 0, -5}, Color: ColorV{1, 1, 1}, Intensity: []float64{1, 1, 1},
		}},
	}
	ray := Ray{Start: Point{0, 0, -5}, Dir: Vector{0, 0, 1}}
	got := addRay(ray, scene)
	sphereOnly := *scene
	sphereOnly.Blobs = nil
	want := addRay(ray, &sphereOnly)
	if want.Red <= 0 || !colorsNear(got, want) {
		t.Fatalf("closer sphere color = %+v, want %+v", got, want)
	}
}

func TestStormBlobIsVisible(t *testing.T) {
	scene, err := NewScene(filepath.Join("..", "data", "sceneStorm.json"))
	if err != nil {
		t.Fatal(err)
	}
	ray := Ray{Start: Point{320, 320, -2000}, Dir: Vector{0, 0, 1}}
	hit, distance := scene.Blobs[0].isBlobIntersected(ray, math.Inf(1))
	if !hit || distance <= 2000 || distance >= 2360 {
		t.Fatalf("storm blob front intersection = (%v, %v), want distance in (2000, 2360)", hit, distance)
	}
	scene.CM.Exposure = 3
	withBlob := addRay(ray, scene)
	withoutBlob := *scene
	withoutBlob.Blobs = nil
	background := addRay(ray, &withoutBlob)
	if colorsNear(withBlob, background) {
		t.Fatalf("blob ray returned only the background: %+v", withBlob)
	}
	if !isFinite(withBlob.Red) || !isFinite(withBlob.Green) || !isFinite(withBlob.Blue) {
		t.Fatalf("blob ray returned nonfinite color: %+v", withBlob)
	}

	scene.Exposure = AutoExposure(scene)
	region := image.Rect(312, 312, 328, 328)
	rendered := image.NewRGBA64(region)
	rects := make(chan image.Rectangle, 1)
	quit := make(chan int, 1)
	rects <- region
	close(rects)
	DrawWorker(scene, rendered, rects, quit)
	<-quit
	minBrightness, maxBrightness := uint32(3*65535), uint32(0)
	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			r, g, b, _ := rendered.At(x, y).RGBA()
			brightness := r + g + b
			minBrightness = min(minBrightness, brightness)
			maxBrightness = max(maxBrightness, brightness)
		}
	}
	if maxBrightness == 0 || maxBrightness == minBrightness {
		t.Fatalf("storm blob patch is empty or uniform: brightness range %d..%d", minBrightness, maxBrightness)
	}
}
