package rayTracer

import (
	"image"
	"image/color"
	"image/draw"
	"math"
)

type CubeMap struct {
	L, R, U, D, B, F *image.RGBA64
	Exposure         float64
}

func CubeMapInit(imgIn image.Image) (cm CubeMap) {
	cm.Exposure = 1
	if imgIn == nil {
		return cm
	}

	bounds := imgIn.Bounds()
	faceWidth := bounds.Dx() / 4
	faceHeight := bounds.Dy() / 3
	if faceWidth == 0 || faceHeight == 0 {
		return cm
	}

	img := image.NewRGBA64(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(img, img.Bounds(), imgIn, bounds.Min, draw.Src)

	face := func(x, y int) *image.RGBA64 {
		sourceBounds := image.Rect(x*faceWidth, y*faceHeight, (x+1)*faceWidth, (y+1)*faceHeight)
		result := image.NewRGBA64(image.Rect(0, 0, faceWidth, faceHeight))
		draw.Draw(result, result.Bounds(), img, sourceBounds.Min, draw.Src)
		return result
	}

	cm.L = face(0, 1)
	cm.R = face(2, 1)
	cm.U = face(1, 0)
	cm.D = face(1, 2)
	cm.B = face(3, 1)
	cm.F = face(1, 1)
	return cm
}

func convertRGBA64(c color.Color) ColorV {
	r, g, b, _ := c.RGBA()
	return ColorV{
		Red:   float64(r) / 65535,
		Green: float64(g) / 65535,
		Blue:  float64(b) / 65535,
	}
}

func inRange(n, min, max int) int {
	if n < min {
		return min
	}
	if n > max {
		return max
	}
	return n
}

func sampleCubeFace(face *image.RGBA64, u, v float64) ColorV {
	if face == nil || face.Bounds().Empty() {
		return ColorV{}
	}
	bounds := face.Bounds()
	x := inRange(int(math.Floor(u*float64(bounds.Dx()))), 0, bounds.Dx()-1)
	y := inRange(int(math.Floor(v*float64(bounds.Dy()))), 0, bounds.Dy()-1)
	return convertRGBA64(face.At(bounds.Min.X+x, bounds.Min.Y+y))
}

func (cm *CubeMap) ReadRay(ray Ray) *ColorV {
	if cm == nil {
		return &ColorV{}
	}

	direction := ray.Dir
	ax, ay, az := math.Abs(direction.X), math.Abs(direction.Y), math.Abs(direction.Z)
	var face *image.RGBA64
	var u, v float64

	switch {
	case ax >= ay && ax >= az && direction.X > 0:
		face = cm.R
		u = (direction.Z/direction.X + 1) * 0.5
		v = (direction.Y/direction.X + 1) * 0.5
	case ax >= ay && ax >= az && direction.X < 0:
		face = cm.L
		u = (direction.Z/direction.X + 1) * 0.5
		v = 1 - (direction.Y/direction.X+1)*0.5
	case ay >= ax && ay >= az && direction.Y < 0:
		face = cm.U
		u = 1 - (direction.X/direction.Y+1)*0.5
		v = (direction.Z/direction.Y + 1) * 0.5
	case ay >= ax && ay >= az && direction.Y > 0:
		face = cm.D
		u = (direction.X/direction.Y + 1) * 0.5
		v = (direction.Z/direction.Y + 1) * 0.5
	case az >= ax && az >= ay && direction.Z < 0:
		face = cm.F
		u = 1 - (direction.X/direction.Z+1)*0.5
		v = 1 - (direction.Y/direction.Z+1)*0.5
	case az >= ax && az >= ay && direction.Z > 0:
		face = cm.B
		u = 1 - (direction.X/direction.Z+1)*0.5
		v = (direction.Y/direction.Z + 1) * 0.5
	}

	outputColor := sampleCubeFace(face, u, v)
	if cm.Exposure != 0 {
		outputColor.Red /= cm.Exposure
		outputColor.Green /= cm.Exposure
		outputColor.Blue /= cm.Exposure
	}
	return &outputColor
}
