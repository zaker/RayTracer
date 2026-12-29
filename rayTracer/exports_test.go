package rayTracer

import (
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPointAndVectorOperations(t *testing.T) {
	point := Point{X: 1, Y: 2, Z: 3}
	vector := Vector{X: 4, Y: 5, Z: 6}

	tests := []struct {
		name string
		got  Vector
		want Vector
	}{
		{"point add vector", point.Add(vector), Vector{X: 5, Y: 7, Z: 9}},
		{"point subtract vector", point.Sub(vector), Vector{X: -3, Y: -3, Z: -3}},
		{"add points", point.AddP(Point{X: 3, Y: 2, Z: 1}), Vector{X: 4, Y: 4, Z: 4}},
		{"subtract points", point.SubP(Point{X: 3, Y: 2, Z: 1}), Vector{X: -2, Y: 0, Z: 2}},
		{"vector add", vector.AddV(Vector{X: 1, Y: 2, Z: 3}), Vector{X: 5, Y: 7, Z: 9}},
		{"vector add points", vector.AddP(Point{X: 1, Y: 2, Z: 3}, Point{X: 4, Y: 5, Z: 6}), Vector{X: 5, Y: 7, Z: 9}},
		{"vector subtract points", vector.SubP(Point{X: 4, Y: 5, Z: 6}, Point{X: 1, Y: 2, Z: 3}), Vector{X: 3, Y: 3, Z: 3}},
		{"vector multiply", vector.MulC(2), Vector{X: 8, Y: 10, Z: 12}},
		{"vector subtract", vector.Sub(Vector{X: 1, Y: 2, Z: 3}), Vector{X: 3, Y: 3, Z: 3}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.got != test.want {
				t.Fatalf("got %+v, want %+v", test.got, test.want)
			}
		})
	}

	mutated := vector
	if got := mutated.AddEq(Vector{X: 1, Y: 2, Z: 3}); got != (Vector{X: 5, Y: 7, Z: 9}) || mutated != got {
		t.Fatalf("AddEq returned %+v and left receiver %+v", got, mutated)
	}
	if got := vector.MulV(Vector{X: 1, Y: 2, Z: 3}); got != 32 {
		t.Fatalf("MulV() = %v, want 32", got)
	}
	if got, want := point.String(), "(1.000000, 2.000000, 3.000000)"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestPointJSONForms(t *testing.T) {
	for _, input := range []string{`[1,2,3]`, `{"X":1,"Y":2,"Z":3}`} {
		var point Point
		if err := json.Unmarshal([]byte(input), &point); err != nil {
			t.Fatalf("Unmarshal(%s) error = %v", input, err)
		}
		if point != (Point{X: 1, Y: 2, Z: 3}) {
			t.Errorf("Unmarshal(%s) = %+v, want (1, 2, 3)", input, point)
		}
	}
	for _, input := range []string{`[1,2]`, `{"X":1,"Y":2}`} {
		var point Point
		if err := json.Unmarshal([]byte(input), &point); err == nil {
			t.Errorf("Unmarshal(%s) succeeded, want a coordinate error", input)
		}
	}
}

func TestColorOperations(t *testing.T) {
	color := ColorV{Red: 0.1, Green: 0.2, Blue: 0.3}
	if got := color.Add(ColorV{Red: 0.4, Green: 0.5, Blue: 0.6}); !colorsNear(got, ColorV{Red: 0.5, Green: 0.7, Blue: 0.9}) {
		t.Fatalf("Add() = %+v, want approximately {0.5, 0.7, 0.9}", got)
	}
	if got := color.Mul(ColorV{Red: 2, Green: 3, Blue: 4}); !colorsNear(got, ColorV{Red: 0.2, Green: 0.6, Blue: 1.2}) {
		t.Fatalf("Mul() = %+v, want approximately {0.2, 0.6, 1.2}", got)
	}
	if got := color.MulC(2); !colorsNear(got, ColorV{Red: 0.2, Green: 0.4, Blue: 0.6}) {
		t.Fatalf("MulC() = %+v, want approximately {0.2, 0.4, 0.6}", got)
	}
	if got := color.AddEq(ColorV{Red: 0.4, Green: 0.5, Blue: 0.6}); !colorsNear(got, ColorV{Red: 0.5, Green: 0.7, Blue: 0.9}) || color != got {
		t.Fatalf("AddEq returned %+v and left receiver %+v", got, color)
	}
}

func colorsNear(got, want ColorV) bool {
	const tolerance = 1e-12
	return math.Abs(got.Red-want.Red) < tolerance &&
		math.Abs(got.Green-want.Green) < tolerance &&
		math.Abs(got.Blue-want.Blue) < tolerance
}

func TestNoise(t *testing.T) {
	if got := Noise(0, 0, 0); got != 0 {
		t.Fatalf("Noise(0, 0, 0) = %v, want 0", got)
	}
	got := Noise(-0.25, 0.5, 0.75)
	if periodic := Noise(255.75, 256.5, -255.25); math.Abs(got-periodic) > 1e-12 {
		t.Fatalf("Noise() is not periodic: %v != %v", got, periodic)
	}
	if got != Noise(-0.25, 0.5, 0.75) {
		t.Fatalf("Noise() changed between identical calls: %v", got)
	}
}

func TestCubeMapInitAndReadRay(t *testing.T) {
	type face struct {
		name  string
		tileX int
		tileY int
		dir   Vector
		color color.RGBA64
	}
	faces := []face{
		{"left", 0, 1, Vector{X: -1, Y: 0, Z: 0}, color.RGBA64{10000, 20000, 30000, 65535}},
		{"right", 2, 1, Vector{X: 1, Y: 0, Z: 0}, color.RGBA64{20000, 30000, 40000, 65535}},
		{"up", 1, 0, Vector{X: 0, Y: -1, Z: 0}, color.RGBA64{30000, 40000, 50000, 65535}},
		{"down", 1, 2, Vector{X: 0, Y: 1, Z: 0}, color.RGBA64{40000, 50000, 60000, 65535}},
		{"back", 3, 1, Vector{X: 0, Y: 0, Z: 1}, color.RGBA64{50000, 55000, 60000, 65535}},
		{"front", 1, 1, Vector{X: 0, Y: 0, Z: -1}, color.RGBA64{60000, 61000, 62000, 65535}},
	}

	atlas := image.NewRGBA64(image.Rect(5, 7, 13, 13))
	for _, face := range faces {
		for y := 0; y < 2; y++ {
			for x := 0; x < 2; x++ {
				atlas.SetRGBA64(5+face.tileX*2+x, 7+face.tileY*2+y, face.color)
			}
		}
	}

	cubeMap := CubeMapInit(atlas)
	if cubeMap.Exposure != 1 {
		t.Fatalf("CubeMapInit() exposure = %v, want 1", cubeMap.Exposure)
	}
	for _, face := range faces {
		t.Run(face.name, func(t *testing.T) {
			got := cubeMap.ReadRay(Ray{Dir: face.dir})
			want := ColorV{
				Red:   float64(face.color.R) / 65535,
				Green: float64(face.color.G) / 65535,
				Blue:  float64(face.color.B) / 65535,
			}
			if math.Abs(got.Red-want.Red) > 1e-6 ||
				math.Abs(got.Green-want.Green) > 1e-6 ||
				math.Abs(got.Blue-want.Blue) > 1e-6 {
				t.Fatalf("ReadRay() = %+v, want %+v", got, want)
			}
		})
	}

	cubeMap.Exposure = 2
	if got := cubeMap.ReadRay(Ray{Dir: Vector{X: 1, Y: 0, Z: 0}}); math.Abs(got.Red-float64(faces[1].color.R)/131070) > 1e-6 {
		t.Fatalf("ReadRay() did not apply exposure: red = %v", got.Red)
	}
	cubeMap.Exposure = 0
	if got := cubeMap.ReadRay(Ray{Dir: Vector{X: 1, Y: 1, Z: 1}}); math.Abs(got.Red-float64(faces[1].color.R)/65535) > 1e-6 {
		t.Fatalf("ReadRay() failed to clamp a cube-map edge: red = %v", got.Red)
	}
}

func TestCubeMapInitHandlesInvalidInput(t *testing.T) {
	for name, source := range map[string]image.Image{
		"nil":       nil,
		"too small": image.NewRGBA(image.Rect(0, 0, 3, 2)),
	} {
		t.Run(name, func(t *testing.T) {
			cubeMap := CubeMapInit(source)
			if cubeMap.L != nil || cubeMap.R != nil || cubeMap.Exposure != 1 {
				t.Fatalf("CubeMapInit() = %+v, want an empty map with unit exposure", cubeMap)
			}
		})
	}
	if got := (*CubeMap)(nil).ReadRay(Ray{Dir: Vector{X: 1, Y: 0, Z: 0}}); *got != (ColorV{}) {
		t.Fatalf("ReadRay() on a nil map = %+v, want zero color", got)
	}
}

func TestInitBlobZonesAndInterpolation(t *testing.T) {
	InitBlobZones()
	InitBlobZones()

	blob := Blob{
		Centers: []Point{{X: 0, Y: 0, Z: 0}, {X: 0, Y: 0, Z: 0}},
		Size:    2,
	}
	if got, want := blob.BlobInterpolation(Point{X: 2, Y: 0, Z: 0}), (Vector{X: 1, Y: 0, Z: 0}); got != want {
		t.Fatalf("BlobInterpolation() = %+v, want %+v", got, want)
	}
	if got := blob.BlobInterpolation(Point{X: 0, Y: 0, Z: 0}); got != (Vector{}) {
		t.Fatalf("BlobInterpolation() at a center = %+v, want zero vector", got)
	}

	hit, distance := (&Blob{Centers: []Point{{X: 0, Y: 0, Z: 0}}, Size: 1}).isBlobIntersected(
		Ray{Start: Point{X: 0, Y: 0, Z: -5}, Dir: Vector{X: 0, Y: 0, Z: 1}},
		100,
	)
	if !hit || math.Abs(distance-4) > 1e-6 {
		t.Fatalf("blob intersection = (%v, %v), want the front surface at 4", hit, distance)
	}
}

func TestNewSceneAndSceneStrings(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	imageDir := filepath.Join(root, "img")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(imageDir, 0o755); err != nil {
		t.Fatal(err)
	}

	atlas := image.NewRGBA64(image.Rect(0, 0, 4, 3))
	if err := writePNG(filepath.Join(imageDir, "cube.png"), atlas); err != nil {
		t.Fatal(err)
	}
	config := map[string]any{
		"Name":        "fixture",
		"CubeMapFile": "cube.png",
		"Image":       ImageS{Width: 32, Height: 24},
		"Materials": []Material{{
			Diffuse:  []float64{0.2, 0.3, 0.4},
			Diffuse2: []float64{0.1, 0.2, 0.3},
			Specular: []float64{0.5, 0.5, 0.5},
			Type:     "turbulence",
		}},
		"Blobs":  []map[string]any{{"Centers": []Point{{X: 1, Y: 2, Z: 3}}, "Size": 2, "Material": 0}},
		"Lights": []map[string]any{{"Position": []float64{4, 5, 6}, "Intensity": []float64{1, 2, 3}}},
	}
	configBytes, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	scenePath := filepath.Join(dataDir, "scene.json")
	if err := os.WriteFile(scenePath, configBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	scene, err := NewScene(scenePath)
	if err != nil {
		t.Fatalf("NewScene() error = %v", err)
	}
	if scene.Name != "fixture" || scene.Image != (ImageS{Width: 32, Height: 24}) {
		t.Fatalf("NewScene() returned unexpected scene: %+v", scene)
	}
	if scene.Blobs[0].invSizeSquare != 0.25 {
		t.Fatalf("NewScene() blob inverse size square = %v, want 0.25", scene.Blobs[0].invSizeSquare)
	}
	if scene.Lights[0].Pos != (Point{X: 4, Y: 5, Z: 6}) {
		t.Fatalf("NewScene() light position = %+v, want (4, 5, 6)", scene.Lights[0].Pos)
	}
	if scene.CM.L == nil {
		t.Fatal("NewScene() did not initialize the cubemap")
	}

	description := scene.String()
	if scene.Strings() != description {
		t.Fatal("Strings() and String() returned different descriptions")
	}
	for _, want := range []string{"Scene: fixture", "Width 32", "Height 24", "Lights", "Materials"} {
		if !strings.Contains(description, want) {
			t.Errorf("String() = %q, missing %q", description, want)
		}
	}
}

func TestBundledScenesLoad(t *testing.T) {
	tests := []struct {
		filename   string
		invalidRef string
	}{
		{"scene.json", "Blobs[0].Material"},
		{"scene2.json", ""},
		{"scene3.json", ""},
		{"scene4.json", ""},
		{"scene5.json", ""},
		{"sceneB.json", ""},
		{"sceneX.json", ""},
		{"sceneStorm.json", ""},
		{"sceneChessboard.json", ""},
	}
	for _, test := range tests {
		t.Run(test.filename, func(t *testing.T) {
			scene, err := NewScene(filepath.Join("..", "data", test.filename))
			if test.invalidRef != "" {
				if err == nil || !strings.Contains(err.Error(), test.invalidRef) {
					t.Fatalf("NewScene() error = %v, want invalid reference %q", err, test.invalidRef)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewScene() error = %v", err)
			}
			if scene.Name == "" {
				t.Fatal("NewScene() returned a scene without a name")
			}
			if test.filename == "scene2.json" {
				if scene.Materials[0].Type != "turbulence" {
					t.Errorf("legacy numeric material type = %q, want turbulence", scene.Materials[0].Type)
				}
				if scene.Blobs[0].Centers[0] != (Point{X: 160, Y: 290, Z: 320}) {
					t.Errorf("legacy blob center = %+v, want (160, 290, 320)", scene.Blobs[0].Centers[0])
				}
				if scene.Lights[0].Pos != (Point{X: 0, Y: 240, Z: -100}) {
					t.Errorf("legacy light position = %+v, want (0, 240, -100)", scene.Lights[0].Pos)
				}
			}
			if test.filename == "sceneStorm.json" {
				if scene.CubeMapFile != "Storm.jpg" || len(scene.Blobs) != 1 || scene.Materials[0].Type != "turbulence" {
					t.Fatalf("storm scene has unexpected settings: %+v", scene)
				}
			}
		})
	}
}

func TestNewSceneReportsInvalidInput(t *testing.T) {
	if _, err := NewScene(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("NewScene() accepted a missing file")
	}

	configDir := t.TempDir()
	badConfig := filepath.Join(configDir, "bad.json")
	if err := os.WriteFile(badConfig, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewScene(badConfig); err == nil {
		t.Fatal("NewScene() accepted malformed JSON")
	}
	missingCubeMap, err := json.Marshal(map[string]any{
		"Name":        "missing-cubemap",
		"CubeMapFile": "missing.png",
		"Image":       ImageS{Width: 1, Height: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(badConfig, missingCubeMap, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewScene(badConfig); err == nil {
		t.Fatal("NewScene() accepted a scene with a missing cubemap")
	}
}

func TestSceneValidate(t *testing.T) {
	if err := validScene().Validate(); err != nil {
		t.Fatalf("Validate() rejected a valid scene: %v", err)
	}

	var nilScene *Scene
	if err := nilScene.Validate(); err == nil {
		t.Fatal("Validate() accepted a nil scene")
	}

	tests := []struct {
		name   string
		field  string
		mutate func(*Scene)
	}{
		{"empty name", "Name", func(s *Scene) { s.Name = " " }},
		{"invalid image size", "Image dimensions", func(s *Scene) { s.Image.Width = 0 }},
		{"invalid reflection", "Reflection", func(s *Scene) { s.Materials[0].Reflection = 1.1 }},
		{"negative transparency", "Transparency", func(s *Scene) { s.Materials[0].Transparency = -0.1 }},
		{"nonfinite transparency", "Transparency", func(s *Scene) { s.Materials[0].Transparency = math.NaN() }},
		{"excess transparency", "Transparency", func(s *Scene) { s.Materials[0].Transparency = 1.1 }},
		{"invalid refractive index", "RefractiveIndex", func(s *Scene) { s.Materials[0].RefractiveIndex = 0.5 }},
		{"nonfinite refractive index", "RefractiveIndex", func(s *Scene) { s.Materials[0].RefractiveIndex = math.Inf(1) }},
		{"unsupported material", "Type", func(s *Scene) { s.Materials[0].Type = "unknown" }},
		{"invalid checker size", "CheckerSize", func(s *Scene) { s.Materials[0].Type = "checker" }},
		{"missing checker color", "Diffuse2", func(s *Scene) {
			s.Materials[0].Type = "checker"
			s.Materials[0].CheckerSize = 10
			s.Materials[0].Diffuse2 = nil
		}},
		{"missing material color", "Diffuse", func(s *Scene) { s.Materials[0].Diffuse = []float64{0.1, 0.2} }},
		{"invalid material index", "Material", func(s *Scene) { s.Spheres[0].Material = 1 }},
		{"nonpositive sphere size", "Size", func(s *Scene) { s.Spheres[0].Size = 0 }},
		{"empty blob centers", "Centers", func(s *Scene) {
			s.Blobs = []Blob{{Size: 1, Material: 0}}
		}},
		{"short light intensity", "Intensity", func(s *Scene) { s.Lights[0].Intensity = []float64{1, 2} }},
		{"nonfinite position", "Position", func(s *Scene) { s.Lights[0].Position[0] = math.NaN() }},
		{"nonfinite exposure", "Exposure", func(s *Scene) { s.Exposure = math.Inf(1) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			scene := validScene()
			test.mutate(scene)
			err := scene.Validate()
			if err == nil || !strings.Contains(err.Error(), test.field) {
				t.Fatalf("Validate() error = %v, want error mentioning %q", err, test.field)
			}
		})
	}
}

func TestSceneJSONTags(t *testing.T) {
	scene := validScene()
	scene.CubeMapFile = "cube.png"
	scene.Blobs[0].invSizeSquare = 0.25
	data, err := json.Marshal(scene)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"Name", "CubeMapFile", "Image", "Materials", "Spheres", "Blobs", "Lights"} {
		if _, ok := fields[field]; !ok {
			t.Errorf("JSON is missing field %q", field)
		}
	}
	if _, ok := fields["CM"]; ok {
		t.Error("derived cubemap should not be serialized")
	}
	var blobs []map[string]json.RawMessage
	if err := json.Unmarshal(fields["Blobs"], &blobs); err != nil {
		t.Fatal(err)
	}
	if _, ok := blobs[0]["invSizeSquare"]; ok {
		t.Error("derived blob value should not be serialized")
	}
}

func TestAutoExposureDrawWorkerAndDraw(t *testing.T) {
	blackCubeMap := CubeMapInit(image.NewRGBA(image.Rect(0, 0, 4, 3)))
	scene := &Scene{
		Image: ImageS{Width: 2, Height: 2},
		CM:    blackCubeMap,
	}
	if got := AutoExposure(scene); got != -1 {
		t.Fatalf("AutoExposure() for a black scene = %v, want -1", got)
	}

	workerImage := image.NewRGBA64(image.Rect(0, 0, 2, 2))
	rects := make(chan image.Rectangle, 1)
	quit := make(chan int, 1)
	rects <- image.Rect(0, 0, 1, 1)
	close(rects)
	DrawWorker(scene, workerImage, rects, quit)
	if <-quit != 1 {
		t.Fatal("DrawWorker() did not signal completion")
	}
	if got := workerImage.RGBA64At(0, 0); got != (color.RGBA64{A: 65535}) {
		t.Fatalf("DrawWorker() pixel = %+v, want opaque black", got)
	}

	rendered := Draw(scene)
	if rendered.Bounds() != image.Rect(0, 0, 2, 2) {
		t.Fatalf("Draw() bounds = %v, want (0,0)-(2,2)", rendered.Bounds())
	}
}

func validScene() *Scene {
	return &Scene{
		Name:  "valid",
		Image: ImageS{Width: 32, Height: 24},
		Materials: []Material{{
			Diffuse:    []float64{0.2, 0.3, 0.4},
			Diffuse2:   []float64{0.1, 0.2, 0.3},
			Specular:   []float64{0.5, 0.5, 0.5},
			Reflection: 0.5,
			Power:      10,
			Bump:       0.2,
			Type:       "turbulence",
		}},
		Spheres: []Sphere{{Pos: Point{X: 1, Y: 2, Z: 3}, Size: 2, Material: 0}},
		Blobs:   []Blob{{Centers: []Point{{X: 1, Y: 2, Z: 3}}, Size: 2, Material: 0}},
		Lights:  []Light{{Position: []float64{4, 5, 6}, Intensity: []float64{1, 2, 3}}},
	}
}

func writePNG(filename string, img image.Image) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, img)
}
