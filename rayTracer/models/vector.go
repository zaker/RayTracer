package models

import (
	"bytes"
	"encoding/json"
	"fmt"
)

const PIOVER180 float64 = 0.017453292519943295769236907684886

type Point struct {
	X float64 `json:"X"`
	Y float64 `json:"Y"`
	Z float64 `json:"Z"`
}

func (p *Point) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) > 0 && data[0] == '[' {
		var coordinates []float64
		if err := json.Unmarshal(data, &coordinates); err != nil {
			return err
		}
		if len(coordinates) != 3 {
			return fmt.Errorf("point must have exactly 3 coordinates, got %d", len(coordinates))
		}
		*p = Point{coordinates[0], coordinates[1], coordinates[2]}
		return nil
	}
	var coordinates struct {
		X *float64 `json:"X"`
		Y *float64 `json:"Y"`
		Z *float64 `json:"Z"`
	}
	if err := json.Unmarshal(data, &coordinates); err != nil {
		return err
	}
	if coordinates.X == nil || coordinates.Y == nil || coordinates.Z == nil {
		return fmt.Errorf("point object must include X, Y, and Z")
	}
	*p = Point{*coordinates.X, *coordinates.Y, *coordinates.Z}
	return nil
}

type Vector struct {
	X float64 `json:"X"`
	Y float64 `json:"Y"`
	Z float64 `json:"Z"`
}

func (v *Vector) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) > 0 && data[0] == '[' {
		var coordinates []float64
		if err := json.Unmarshal(data, &coordinates); err != nil {
			return err
		}
		if len(coordinates) != 3 {
			return fmt.Errorf("vector must have exactly 3 coordinates, got %d", len(coordinates))
		}
		*v = Vector{coordinates[0], coordinates[1], coordinates[2]}
		return nil
	}
	var coordinates struct {
		X *float64 `json:"X"`
		Y *float64 `json:"Y"`
		Z *float64 `json:"Z"`
	}
	if err := json.Unmarshal(data, &coordinates); err != nil {
		return err
	}
	if coordinates.X == nil || coordinates.Y == nil || coordinates.Z == nil {
		return fmt.Errorf("vector object must include X, Y, and Z")
	}
	*v = Vector{*coordinates.X, *coordinates.Y, *coordinates.Z}
	return nil
}

func (v *Vector) AddEq(v2 Vector) Vector {
	v.X += v2.X
	v.Y += v2.Y
	v.Z += v2.Z
	return *v
}

func (p Point) Add(v Vector) Vector {
	return Vector{p.X + v.X, p.Y + v.Y, p.Z + v.Z}
}

func (p Point) Sub(v Vector) Vector {
	return Vector{p.X - v.X, p.Y - v.Y, p.Z - v.Z}
}

func (p Point) AddP(v Point) Vector {
	return Vector{p.X + v.X, p.Y + v.Y, p.Z + v.Z}
}

func (p Point) SubP(v Point) Vector {
	return Vector{p.X - v.X, p.Y - v.Y, p.Z - v.Z}
}

func (p Point) String() string {
	return fmt.Sprintf("(%f, %f, %f)", p.X, p.Y, p.Z)
}

func (v Vector) AddV(v2 Vector) Vector {
	return Vector{v.X + v2.X, v.Y + v2.Y, v.Z + v2.Z}
}

func (v Vector) AddP(p1, p2 Point) Vector {
	return Vector{p1.X + p2.X, p1.Y + p2.Y, p1.Z + p2.Z}
}

func (v Vector) SubP(p1, p2 Point) Vector {
	return Vector{p1.X - p2.X, p1.Y - p2.Y, p1.Z - p2.Z}
}

func (v Vector) Sub(v2 Vector) Vector {
	return Vector{v.X - v2.X, v.Y - v2.Y, v.Z - v2.Z}
}

func (v Vector) MulC(c float64) Vector {
	return Vector{v.X * c, v.Y * c, v.Z * c}
}

func (v1 Vector) MulV(v2 Vector) float64 {
	return v1.X*v2.X + v1.Y*v2.Y + v1.Z*v2.Z
}

func (v Vector) Cross(v2 Vector) Vector {
	return Vector{
		v.Y*v2.Z - v.Z*v2.Y,
		v.Z*v2.X - v.X*v2.Z,
		v.X*v2.Y - v.Y*v2.X,
	}
}
