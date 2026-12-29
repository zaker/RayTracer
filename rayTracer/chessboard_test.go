package rayTracer

import (
	"image"
	"image/color"
	"math"
	"path/filepath"
	"testing"
)

func TestCheckerColorsAcrossTileBoundaries(t *testing.T) {
	scene := &Scene{
		Materials: []Material{{
			Type:        "checker",
			CheckerSize: 10,
			Diffuse:     []float64{1, 0, 0},
			Diffuse2:    []float64{0, 1, 0},
			Specular:    []float64{0, 0, 0},
		}},
		Planes: []Plane{{Pos: Point{X: 0, Y: 0, Z: 1}, Normal: Vector{X: 0, Y: 0, Z: -1}}},
		Lights: []Light{{
			Pos: Point{X: 0, Y: 0, Z: -1000}, Color: ColorV{Red: 1, Green: 1, Blue: 1}, Intensity: []float64{1, 1, 1},
		}},
	}
	for _, test := range []struct {
		x       float64
		wantRed bool
	}{
		{1, true},
		{11, false},
		{-1, false},
		{-11, true},
	} {
		got := addRay(Ray{Start: Point{X: test.x, Y: 0, Z: -5}, Dir: Vector{X: 0, Y: 0, Z: 1}}, scene)
		if test.wantRed && (got.Red <= 0 || got.Green != 0) ||
			!test.wantRed && (got.Green <= 0 || got.Red != 0) {
			t.Errorf("checker at x=%v = %+v, wantRed=%v", test.x, got, test.wantRed)
		}
	}
}

func TestRefraction(t *testing.T) {
	direction := Vector{X: 0.5, Y: 0, Z: math.Sqrt(0.75)}
	for _, test := range []struct {
		name   string
		normal Vector
		wantX  float64
	}{
		{"entering glass", Vector{X: 0, Y: 0, Z: -1}, 1.0 / 3},
		{"leaving glass", Vector{X: 0, Y: 0, Z: 1}, 0.75},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, ok := refract(direction, test.normal, 1.5)
			if !ok || math.Abs(got.X-test.wantX) > 1e-12 ||
				math.Abs(got.MulV(got)-1) > 1e-12 || got.Z <= 0 {
				t.Fatalf("refract() = (%+v, %v), want x=%v and a unit direction", got, ok, test.wantX)
			}
		})
	}
	if _, ok := refract(Vector{X: 0.9, Y: 0, Z: math.Sqrt(0.19)}, Vector{X: 0, Y: 0, Z: 1}, 1.5); ok {
		t.Fatal("expected total internal reflection")
	}
}

func TestTotalInternalReflectionDoesNotLeakBackground(t *testing.T) {
	face := image.NewRGBA64(image.Rect(0, 0, 1, 1))
	face.SetRGBA64(0, 0, color.RGBA64{R: 65535, G: 65535, B: 65535, A: 65535})
	scene := &Scene{
		Materials: []Material{{Transparency: 1, RefractiveIndex: 1.5}},
		Spheres:   []Sphere{{Size: 1}},
		CM:        CubeMap{L: face, R: face, U: face, D: face, B: face, F: face, Exposure: 1},
	}
	got := addRay(Ray{Start: Point{X: 0, Y: 0, Z: 0.9}, Dir: Vector{X: 1, Y: 0, Z: 0}}, scene)
	if !colorsNear(got, ColorV{}) {
		t.Fatalf("trapped ray leaked background light: %+v", got)
	}
}

func TestTransparentSphereTransmitsBackground(t *testing.T) {
	face := image.NewRGBA64(image.Rect(0, 0, 1, 1))
	face.SetRGBA64(0, 0, color.RGBA64{R: 65535, G: 65535, B: 65535, A: 65535})
	scene := &Scene{
		Materials: []Material{{}},
		Spheres:   []Sphere{{Size: 1}},
		CM:        CubeMap{B: face, Exposure: 1},
	}
	ray := Ray{Start: Point{X: 0, Y: 0, Z: -5}, Dir: Vector{X: 0, Y: 0, Z: 1}}
	for _, test := range []struct {
		transparency float64
		want         float64
	}{
		{0, 0},
		{0.5, 0.25},
		{1, 1},
	} {
		scene.Materials[0].Transparency = test.transparency
		got := addRay(ray, scene)
		if math.Abs(got.Red-test.want) > 1e-9 {
			t.Errorf("transparency %v: got %+v, want red %v", test.transparency, got, test.want)
		}
	}
}

func TestTransparentSphereLetsLightThrough(t *testing.T) {
	scene := &Scene{
		Materials: []Material{
			{Color: ColorV{Red: 1, Green: 1, Blue: 1}, Specular: []float64{0, 0, 0}},
			{Transparency: 0.5, Specular: []float64{0, 0, 0}},
		},
		Planes:  []Plane{{Pos: Point{X: 0, Y: 0, Z: 1}, Normal: Vector{X: 0, Y: 0, Z: -1}}},
		Spheres: []Sphere{{Pos: Point{X: 0, Y: 0, Z: -5}, Size: 1, Material: 1}},
		Lights: []Light{{
			Pos: Point{X: 0, Y: 0, Z: -10}, Color: ColorV{Red: 1, Green: 1, Blue: 1}, Intensity: []float64{1, 1, 1},
		}},
	}
	ray := Ray{Start: Point{X: 0, Y: 0, Z: -2}, Dir: Vector{X: 0, Y: 0, Z: 1}}
	for _, test := range []struct {
		transparency float64
		want         float64
	}{
		{0, 0},
		{0.5, 0.5},
		{1, 1},
	} {
		scene.Materials[1].Transparency = test.transparency
		got := addRay(ray, scene)
		if math.Abs(got.Red-test.want) > 1e-9 {
			t.Errorf("transparency %v: shadow red = %v, want %v", test.transparency, got.Red, test.want)
		}
	}
}

func TestChessboardSceneHasTransparentSphere(t *testing.T) {
	scene, err := NewScene(filepath.Join("..", "data", "sceneChessboard.json"))
	if err != nil {
		t.Fatal(err)
	}
	sphere := scene.Spheres[2]
	if scene.Materials[sphere.Material].Transparency <= 0 {
		t.Fatal("golden sphere is opaque")
	}
	if scene.Materials[sphere.Material].RefractiveIndex != 1.5 {
		t.Fatal("golden sphere does not use a glass refractive index")
	}
	ray := Ray{Start: Point{X: 90, Y: 258, Z: -2000}, Dir: Vector{X: 0, Y: 0, Z: 1}}
	transparent := addRay(ray, scene)
	scene.Materials[sphere.Material].Transparency = 0
	opaque := addRay(ray, scene)
	if colorsNear(transparent, opaque) {
		t.Fatalf("transparent sphere renders identically to opaque: %+v", transparent)
	}
}

func TestChessboardSceneRefractionChangesImage(t *testing.T) {
	scene, err := NewScene(filepath.Join("..", "data", "sceneChessboard.json"))
	if err != nil {
		t.Fatal(err)
	}
	ray := Ray{Start: Point{X: 75, Y: 250, Z: -2000}, Dir: Vector{X: 0, Y: 0, Z: 1}}
	glass := addRay(ray, scene)
	scene.Materials[scene.Spheres[2].Material].RefractiveIndex = 1
	straight := addRay(ray, scene)
	if math.Abs(glass.Red-straight.Red) < 0.02 &&
		math.Abs(glass.Green-straight.Green) < 0.02 &&
		math.Abs(glass.Blue-straight.Blue) < 0.02 {
		t.Fatalf("refraction did not visibly change the ray: glass %+v, straight %+v", glass, straight)
	}
}

func TestChessboardSceneMirror(t *testing.T) {
	scene, err := NewScene(filepath.Join("..", "data", "sceneChessboard.json"))
	if err != nil {
		t.Fatal(err)
	}
	ray := Ray{Start: Point{X: 520, Y: 210, Z: -2000}, Dir: Vector{X: 0, Y: 0, Z: 1}}
	if hit, _, _ := scene.Polygons[0].hitPolygon(ray, math.Inf(1)); !hit {
		t.Fatal("ray aimed at mirror missed the polygon")
	}
	withSpheres := addRay(ray, scene)
	withoutSpheres := *scene
	withoutSpheres.Spheres = nil
	background := addRay(ray, &withoutSpheres)
	if withSpheres.Blue <= withSpheres.Red || withSpheres.Blue <= background.Blue+0.02 {
		t.Fatalf("mirror did not reflect the blue sphere: with spheres %+v, without %+v", withSpheres, background)
	}
}

func TestObjectBehindLightDoesNotShadowChecker(t *testing.T) {
	scene := &Scene{
		Materials: []Material{{
			Type: "checker", CheckerSize: 10,
			Diffuse: []float64{1, 1, 1}, Diffuse2: []float64{1, 1, 1},
			Specular: []float64{0, 0, 0},
		}},
		Planes:  []Plane{{Pos: Point{X: 0, Y: 0, Z: 1}, Normal: Vector{X: 0, Y: 0, Z: -1}}},
		Spheres: []Sphere{{Pos: Point{X: 0, Y: 0, Z: -20}, Size: 2}},
		Lights: []Light{{
			Pos: Point{X: 0, Y: 0, Z: -10}, Color: ColorV{Red: 1, Green: 1, Blue: 1}, Intensity: []float64{1, 1, 1},
		}},
	}
	got := addRay(Ray{Start: Point{X: 0, Y: 0, Z: -5}, Dir: Vector{X: 0, Y: 0, Z: 1}}, scene)
	if got.Red < 0.9 {
		t.Fatalf("sphere behind light shadowed the floor: %+v", got)
	}
}
