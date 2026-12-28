package rayTracer

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
)

type Material struct {
	Diffuse         []float64 `json:"Diffuse,omitempty"`
	Diffuse2        []float64 `json:"Diffuse2,omitempty"`
	Color           ColorV    `json:"Color,omitempty"`
	Reflection      float64   `json:"Reflection"`
	Transparency    float64   `json:"Transparency,omitempty"`
	RefractiveIndex float64   `json:"RefractiveIndex,omitempty"`
	Specular        []float64 `json:"Specular,omitempty"`
	Power           float64   `json:"Power"`
	Bump            float64   `json:"Bump"`
	Type            string    `json:"Type,omitempty"`
	CheckerSize     float64   `json:"CheckerSize,omitempty"`
}

func (m *Material) UnmarshalJSON(data []byte) error {
	type materialAlias Material
	decoded := struct {
		*materialAlias
		Type json.RawMessage `json:"Type"`
	}{
		materialAlias: (*materialAlias)(m),
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	if len(decoded.Type) == 0 || string(decoded.Type) == "null" {
		return nil
	}

	if err := json.Unmarshal(decoded.Type, &m.Type); err == nil {
		return nil
	}
	var typeCode float64
	if err := json.Unmarshal(decoded.Type, &typeCode); err != nil {
		return fmt.Errorf("material type must be a string or numeric code: %w", err)
	}
	switch typeCode {
	case 0:
		m.Type = "gouraud"
	case 1:
		m.Type = "turbulence"
	case 2:
		m.Type = "marble"
	default:
		return fmt.Errorf("unknown material type code %v", typeCode)
	}
	return nil
}

type Sphere struct {
	Center   []float64 `json:"Center,omitempty"`
	Pos      Point     `json:"Pos,omitempty"`
	Size     int       `json:"Size"`
	Material int       `json:"Material"`
}
type Blob struct {
	Centers       []Point `json:"Centers"`
	invSizeSquare float64 `json:"-"`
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
type Polygon struct {
	Vertices []Point `json:"Vertices,omitempty"`
	Points   []Point `json:"Points,omitempty"`
	A        Point   `json:"A,omitempty"`
	B        Point   `json:"B,omitempty"`
	C        Point   `json:"C,omitempty"`
	Normal   Vector  `json:"Normal,omitempty"`
	Material int     `json:"Material"`
}
type Light struct {
	Position  []float64 `json:"Position,omitempty"`
	Pos       Point     `json:"-"`
	Intensity []float64 `json:"Intensity"`
	Color     ColorV    `json:"Color,omitempty"`
}
type ImageS struct {
	Width  int `json:"Width"`
	Height int `json:"Height"`
}
type Scene struct {
	Name        string     `json:"Name"`
	CubeMapFile string     `json:"CubeMapFile,omitempty"`
	Materials   []Material `json:"Materials,omitempty"`
	Spheres     []Sphere   `json:"Spheres,omitempty"`
	Blobs       []Blob     `json:"Blobs,omitempty"`
	Planes      []Plane    `json:"Planes,omitempty"`
	Polygons    []Polygon  `json:"Polygons,omitempty"`
	Lights      []Light    `json:"Lights,omitempty"`
	Exposure    float64    `json:"Exposure,omitempty"`
	CM          CubeMap    `json:"-"`
	Image       ImageS     `json:"Image"`
}

func (s *Scene) Validate() error {
	if s == nil {
		return errors.New("scene is nil")
	}
	if strings.TrimSpace(s.Name) == "" {
		return errors.New("Name must not be empty")
	}
	if s.Image.Width <= 0 || s.Image.Height <= 0 {
		return fmt.Errorf("Image dimensions must be positive, got %dx%d", s.Image.Width, s.Image.Height)
	}
	if !isFinite(s.Exposure) {
		return errors.New("Exposure must be finite")
	}
	if len(s.Materials) == 0 && (len(s.Spheres) > 0 || len(s.Blobs) > 0 || len(s.Planes) > 0 || len(s.Polygons) > 0) {
		return errors.New("objects require at least one material")
	}

	for i, material := range s.Materials {
		field := fmt.Sprintf("Materials[%d]", i)
		switch material.Type {
		case "", "gouraud", "turbulence", "marble", "checker":
		default:
			return fmt.Errorf("%s.Type has unsupported value %q", field, material.Type)
		}
		if !isFinite(material.Reflection) || material.Reflection < 0 || material.Reflection > 1 {
			return fmt.Errorf("%s.Reflection must be between 0 and 1", field)
		}
		if !isFinite(material.Transparency) || material.Transparency < 0 || material.Transparency > 1 {
			return fmt.Errorf("%s.Transparency must be between 0 and 1", field)
		}
		if !isFinite(material.RefractiveIndex) || (material.RefractiveIndex != 0 && material.RefractiveIndex < 1) {
			return fmt.Errorf("%s.RefractiveIndex must be zero (unset) or at least 1", field)
		}
		if !isFinite(material.Power) || material.Power < 0 {
			return fmt.Errorf("%s.Power must be finite and non-negative", field)
		}
		if !isFinite(material.Bump) || material.Bump < 0 || material.Bump > 1 {
			return fmt.Errorf("%s.Bump must be between 0 and 1", field)
		}
		for name, values := range map[string][]float64{
			"Diffuse":  material.Diffuse,
			"Diffuse2": material.Diffuse2,
			"Specular": material.Specular,
		} {
			if err := validateRGB(field+"."+name, values, false); err != nil {
				return err
			}
		}
		if material.Type == "turbulence" || material.Type == "marble" || material.Type == "checker" {
			for name, values := range map[string][]float64{
				"Diffuse":  material.Diffuse,
				"Diffuse2": material.Diffuse2,
			} {
				if err := validateRGB(field+"."+name, values, true); err != nil {
					return err
				}
			}
			if material.Type == "checker" && (!isFinite(material.CheckerSize) || material.CheckerSize <= 0) {
				return fmt.Errorf("%s.CheckerSize must be finite and positive", field)
			}
		}
		if len(s.Lights) > 0 {
			if err := validateRGB(field+".Specular", material.Specular, true); err != nil {
				return err
			}
		}
		if err := validateColor(field+".Color", material.Color); err != nil {
			return err
		}
	}

	for i, sphere := range s.Spheres {
		field := fmt.Sprintf("Spheres[%d]", i)
		if sphere.Size <= 0 {
			return fmt.Errorf("%s.Size must be positive", field)
		}
		if err := validateMaterialIndex(field, sphere.Material, len(s.Materials)); err != nil {
			return err
		}
		if len(sphere.Center) != 0 {
			if err := validateVector3(field+".Center", sphere.Center, true, false); err != nil {
				return err
			}
		}
		if err := validatePoint(field+".Pos", sphere.Pos); err != nil {
			return err
		}
	}

	for i, blob := range s.Blobs {
		field := fmt.Sprintf("Blobs[%d]", i)
		if !isFinite(blob.Size) || blob.Size <= 0 {
			return fmt.Errorf("%s.Size must be finite and positive", field)
		}
		if len(blob.Centers) == 0 {
			return fmt.Errorf("%s.Centers must not be empty", field)
		}
		if err := validateMaterialIndex(field, blob.Material, len(s.Materials)); err != nil {
			return err
		}
		for j, center := range blob.Centers {
			if err := validatePoint(fmt.Sprintf("%s.Centers[%d]", field, j), center); err != nil {
				return err
			}
		}
	}

	for i, plane := range s.Planes {
		field := fmt.Sprintf("Planes[%d]", i)
		if err := validateMaterialIndex(field, plane.Material, len(s.Materials)); err != nil {
			return err
		}
		originCount := 0
		if plane.Point != (Point{}) {
			originCount++
		}
		if plane.Pos != (Point{}) {
			originCount++
		}
		if len(plane.Position) > 0 {
			originCount++
		}
		if originCount == 0 {
			return fmt.Errorf("%s must define Point, Pos, or Position", field)
		}
		if len(plane.Position) > 0 {
			if err := validateVector3(field+".Position", plane.Position, true, false); err != nil {
				return err
			}
		}
		normalLength := plane.Normal.MulV(plane.Normal)
		if !isFinite(normalLength) || normalLength <= 0 {
			return fmt.Errorf("%s.Normal must be a finite nonzero vector", field)
		}
	}

	for i, polygon := range s.Polygons {
		field := fmt.Sprintf("Polygons[%d]", i)
		if err := validateMaterialIndex(field, polygon.Material, len(s.Materials)); err != nil {
			return err
		}
		vertices := polygon.Vertices
		if len(vertices) == 0 {
			vertices = polygon.Points
		}
		if len(vertices) == 0 && (polygon.A != (Point{}) || polygon.B != (Point{}) || polygon.C != (Point{})) {
			vertices = []Point{polygon.A, polygon.B, polygon.C}
		}
		if len(vertices) < 3 {
			return fmt.Errorf("%s must define at least 3 vertices", field)
		}
		for j, vertex := range vertices {
			if err := validatePoint(fmt.Sprintf("%s.Vertices[%d]", field, j), vertex); err != nil {
				return err
			}
		}
	}

	for i, light := range s.Lights {
		field := fmt.Sprintf("Lights[%d]", i)
		if err := validateVector3(field+".Position", light.Position, true, false); err != nil {
			return err
		}
		if err := validatePoint(field+".Pos", light.Pos); err != nil {
			return err
		}
		if err := validateRGB(field+".Intensity", light.Intensity, true); err != nil {
			return err
		}
		if err := validateColor(field+".Color", light.Color); err != nil {
			return err
		}
	}
	return nil
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func validateRGB(field string, values []float64, required bool) error {
	return validateVector3(field, values, required, true)
}

func validateVector3(field string, values []float64, required, nonNegative bool) error {
	if len(values) == 0 && !required {
		return nil
	}
	if len(values) != 3 {
		return fmt.Errorf("%s must contain exactly 3 values", field)
	}
	for _, value := range values {
		if !isFinite(value) {
			return fmt.Errorf("%s values must be finite", field)
		}
		if nonNegative && value < 0 {
			return fmt.Errorf("%s values must be finite and non-negative", field)
		}
	}
	return nil
}

func validateColor(field string, value ColorV) error {
	for _, channel := range []float64{value.Red, value.Green, value.Blue} {
		if !isFinite(channel) || channel < 0 {
			return fmt.Errorf("%s channels must be finite and non-negative", field)
		}
	}
	return nil
}

func validatePoint(field string, point Point) error {
	for _, coordinate := range []float64{point.X, point.Y, point.Z} {
		if !isFinite(coordinate) {
			return fmt.Errorf("%s coordinates must be finite", field)
		}
	}
	return nil
}

func validateMaterialIndex(field string, index, materialCount int) error {
	if index < 0 || index >= materialCount {
		return fmt.Errorf("%s.Material references invalid material index %d", field, index)
	}
	return nil
}

func openCubeMap(sceneFile, imageFile string) (*os.File, error) {
	paths := []string{
		filepath.Join(filepath.Dir(sceneFile), imageFile),
		filepath.Join(filepath.Dir(sceneFile), "..", "img", imageFile),
		filepath.Join("img", imageFile),
	}

	var lastErr error
	for _, path := range paths {
		file, err := os.Open(path)
		if err == nil {
			return file, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		lastErr = err
	}
	return nil, fmt.Errorf("open cubemap %q: %w", imageFile, lastErr)
}

func NewScene(file string) (s *Scene, err error) {
	cfgJSON, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("read scene %q: %w", file, err)
	}

	var envelope struct {
		Scene json.RawMessage `json:"Scene"`
	}
	if err := json.Unmarshal(cfgJSON, &envelope); err != nil {
		return nil, fmt.Errorf("parse scene %q: %w", file, err)
	}
	sceneJSON := cfgJSON
	if len(envelope.Scene) > 0 {
		sceneJSON = envelope.Scene
	}

	s = &Scene{}
	config := struct {
		*Scene
		CubeMap string `json:"CubeMap"`
	}{Scene: s}
	if err := json.Unmarshal(sceneJSON, &config); err != nil {
		return nil, fmt.Errorf("parse scene %q: %w", file, err)
	}
	if s.CubeMapFile == "" {
		s.CubeMapFile = config.CubeMap
	}

	for i := range s.Spheres {
		if len(s.Spheres[i].Center) >= 3 {
			s.Spheres[i].Pos = Point{
				X: s.Spheres[i].Center[0],
				Y: s.Spheres[i].Center[1],
				Z: s.Spheres[i].Center[2],
			}
		}
	}
	for i := range s.Blobs {
		if s.Blobs[i].Size != 0 {
			s.Blobs[i].invSizeSquare = 1 / (s.Blobs[i].Size * s.Blobs[i].Size)
		}
	}
	for i := range s.Materials {
		if s.Materials[i].Color == (ColorV{}) && len(s.Materials[i].Diffuse) >= 3 {
			s.Materials[i].Color = ColorV{
				Red:   s.Materials[i].Diffuse[0],
				Green: s.Materials[i].Diffuse[1],
				Blue:  s.Materials[i].Diffuse[2],
			}
		}
	}
	for i := range s.Lights {
		if len(s.Lights[i].Position) >= 3 {
			s.Lights[i].Pos = Point{
				X: s.Lights[i].Position[0],
				Y: s.Lights[i].Position[1],
				Z: s.Lights[i].Position[2],
			}
		}
		if s.Lights[i].Color == (ColorV{}) && len(s.Lights[i].Intensity) >= 3 {
			s.Lights[i].Color = ColorV{
				Red:   s.Lights[i].Intensity[0],
				Green: s.Lights[i].Intensity[1],
				Blue:  s.Lights[i].Intensity[2],
			}
		}
	}
	if err := s.Validate(); err != nil {
		return nil, fmt.Errorf("validate scene %q: %w", file, err)
	}

	s.CM = CubeMap{Exposure: 1}
	if s.CubeMapFile != "" {
		cmF, err := openCubeMap(file, s.CubeMapFile)
		if err != nil {
			return nil, err
		}
		cmImg, _, err := image.Decode(cmF)
		closeErr := cmF.Close()
		if err != nil {
			return nil, errors.Join(fmt.Errorf("decode cubemap %q: %w", s.CubeMapFile, err), closeErr)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("close cubemap %q: %w", s.CubeMapFile, closeErr)
		}
		s.CM = CubeMapInit(cmImg)
	}
	InitBlobZones()
	return s, nil
}

func (s *Scene) Strings() string {
	return s.String()
}

func (s *Scene) String() string {
	var result strings.Builder
	fmt.Fprintln(&result, "Scene:", s.Name)
	fmt.Fprintln(&result, "Image:")
	fmt.Fprintf(&result, "\tWidth %d\n\tHeight %d\n", s.Image.Width, s.Image.Height)
	fmt.Fprintln(&result, "Spheres")
	for i := range s.Spheres {
		fmt.Fprintf(&result, "\t%v\n\t%d\n\t%d\n", s.Spheres[i].Center, s.Spheres[i].Size, s.Spheres[i].Material)
	}
	fmt.Fprintln(&result, "Lights")
	for i := range s.Lights {
		fmt.Fprintf(&result, "\t%v\n\t%v\n", s.Lights[i].Position, s.Lights[i].Intensity)
	}
	fmt.Fprintln(&result, "Materials")
	for i := range s.Materials {
		fmt.Fprintf(&result, "\t%v\n\t%f\n", s.Materials[i].Diffuse, s.Materials[i].Reflection)
	}
	return result.String()
}
