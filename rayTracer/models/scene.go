package models

import (
	"encoding/json"
	"fmt"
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
	}{materialAlias: (*materialAlias)(m)}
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
	Image       ImageS     `json:"Image"`
}
