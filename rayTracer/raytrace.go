package rayTracer

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"runtime"
)

type Ray struct {
	Start Point
	Dir   Vector
}

func min16(f float64) uint16 {
	if f <= 0 {
		return 0
	}
	if f >= 1 {
		return 65535
	}
	return uint16(f * 65535)
}
func (s *Sphere) hitSphere(r Ray, t float64) (bool, float64) {
	// Intersection of a ray and a sphere
	// Check the articles for the rationale
	// NB : this is probably a naive solution
	// that could cause precision problems
	// but that will do it for now.
	dist := s.Pos.Sub(Vector{X: r.Start.X, Y: r.Start.Y, Z: r.Start.Z})
	B := r.Dir.MulV(dist)
	D := B*B - dist.MulV(dist) + float64(s.Size*s.Size)
	if D < 0.0 {

		return false, t
	}

	t0 := B - math.Sqrt(D)
	t1 := B + math.Sqrt(D)
	retvalue := false
	if t0 > 0.1 && t0 < t {
		t = t0
		retvalue = true
	}

	if t1 > 0.1 && t1 < t {
		t = t1
		retvalue = true
	}

	return retvalue, t
}

func (p *Plane) hitPlane(r Ray, t float64) (bool, float64, Vector) {
	if p == nil {
		return false, t, Vector{}
	}
	origin := p.Point
	if p.Pos != (Point{}) {
		origin = p.Pos
	} else if len(p.Position) == 3 {
		origin = Point{X: p.Position[0], Y: p.Position[1], Z: p.Position[2]}
	}
	normal := p.Normal
	length := math.Sqrt(normal.MulV(normal))
	if length == 0 {
		return false, t, normal
	}
	normal = normal.MulC(1 / length)
	denominator := normal.MulV(r.Dir)
	if math.Abs(denominator) < 1e-9 {
		return false, t, normal
	}
	difference := origin.Sub(Vector{X: r.Start.X, Y: r.Start.Y, Z: r.Start.Z})
	distance := difference.MulV(normal) / denominator
	if distance > 0.1 && distance < t {
		return true, distance, normal
	}
	return false, t, normal
}

func (poly *Polygon) vertices() []Point {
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

func (poly *Polygon) hitPolygon(r Ray, t float64) (bool, float64, Vector) {
	vertices := poly.vertices()
	if len(vertices) < 3 {
		return false, t, Vector{}
	}
	a := vertices[0]
	ab := vertices[1].SubP(a)
	ac := vertices[2].SubP(a)
	normal := Vector{
		X: ab.Y*ac.Z - ab.Z*ac.Y,
		Y: ab.Z*ac.X - ab.X*ac.Z,
		Z: ab.X*ac.Y - ab.Y*ac.X,
	}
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
	distance := a.Sub(Vector{X: r.Start.X, Y: r.Start.Y, Z: r.Start.Z}).MulV(normal) / denominator
	if distance <= 0.1 || distance >= t {
		return false, t, normal
	}
	hit := r.Start.Add(r.Dir.MulC(distance))

	maxAxis := 0
	maxAbs := math.Abs(normal.X)
	if math.Abs(normal.Y) > maxAbs {
		maxAxis, maxAbs = 1, math.Abs(normal.Y)
	}
	if math.Abs(normal.Z) > maxAbs {
		maxAxis = 2
	}
	inside := true
	for i := 0; i < len(vertices); i++ {
		j := (i + 1) % len(vertices)
		var edge, hp Vector
		switch maxAxis {
		case 0:
			edge = Vector{X: vertices[j].Z - vertices[i].Z, Y: vertices[j].Y - vertices[i].Y, Z: 0}
			hp = Vector{X: hit.Z - vertices[i].Z, Y: hit.Y - vertices[i].Y, Z: 0}
		case 1:
			edge = Vector{X: vertices[j].X - vertices[i].X, Y: vertices[j].Z - vertices[i].Z, Z: 0}
			hp = Vector{X: hit.X - vertices[i].X, Y: hit.Z - vertices[i].Z, Z: 0}
		default:
			edge = Vector{X: vertices[j].X - vertices[i].X, Y: vertices[j].Y - vertices[i].Y, Z: 0}
			hp = Vector{X: hit.X - vertices[i].X, Y: hit.Y - vertices[i].Y, Z: 0}
		}
		if edge.X*hp.Y-edge.Y*hp.X < 0 {
			inside = false
			break
		}
	}
	if inside {
		return true, distance, normal
	}
	return false, t, normal
}

func refract(direction, normal Vector, index float64) (Vector, bool) {
	if index == 0 {
		index = 1
	}
	cosine := -direction.MulV(normal)
	ratio := 1 / index
	if cosine < 0 {
		normal = normal.MulC(-1)
		cosine = -cosine
		ratio = index
	}
	parallel := direction.AddV(normal.MulC(cosine)).MulC(ratio)
	sinSquared := parallel.MulV(parallel)
	if sinSquared > 1 {
		return Vector{}, false
	}
	return parallel.Sub(normal.MulC(math.Sqrt(1 - sinSquared))), true
}

func addRay(viewRay Ray, s *Scene) ColorV {
	return addRayFromDepth(viewRay, s, 0)
}

func addRayFromDepth(viewRay Ray, s *Scene, level int) ColorV {
	output := ColorV{Red: 0.0, Green: 0.0, Blue: 0.0}
	coef := 1.0

	for coef > 0.0 && level < 10 {
		// Looking for the closest intersection
		t := math.Inf(1)
		currentSphere := -1
		currentBlob := -1
		currentPlane := -1
		currentPolygon := -1

		for i, b := range s.Blobs {
			hit := false

			hit, t = b.isBlobIntersected(viewRay, t)
			if hit {

				currentBlob = i
				currentSphere = -1
				currentPlane = -1
				currentPolygon = -1
			}
		}

		for i := range s.Spheres {
			hit := false
			hit, t = s.Spheres[i].hitSphere(viewRay, t)

			if hit {

				currentSphere = i
				currentBlob = -1
				currentPlane = -1
				currentPolygon = -1
			}
		}

		for i := range s.Planes {
			hit, distance, _ := s.Planes[i].hitPlane(viewRay, t)
			if hit {
				t = distance
				currentPlane = i
				currentSphere = -1
				currentBlob = -1
				currentPolygon = -1
			}
		}

		for i := range s.Polygons {
			hit, distance, _ := s.Polygons[i].hitPolygon(viewRay, t)
			if hit {
				t = distance
				currentPolygon = i
				currentSphere = -1
				currentBlob = -1
				currentPlane = -1
			}
		}

		ptHitPoint := viewRay.Start.Add(viewRay.Dir.MulC(t))
		// ptHitVector := viewRay.Start.AddP(viewRay.Dir.MulC(t))

		var normal Vector
		var currentMat Material
		if currentBlob != -1 {
			// ptHitPoint =
			normal = s.Blobs[currentBlob].BlobInterpolation(Point{X: ptHitPoint.X, Y: ptHitPoint.Y, Z: ptHitPoint.Z})
			temp := normal.MulV(normal)
			if temp == 0.0 {
				break
			}
			temp = math.Pow(temp, -0.5)
			normal = normal.MulC(temp)
			currentMat = s.Materials[s.Blobs[currentBlob].Material]
		} else if currentSphere != -1 {

			// ptHitPoint = viewRay.Start.Add(viewRay.Dir.MulC(t))
			tmP := s.Spheres[currentSphere].Pos

			normal = ptHitPoint.Sub(Vector{X: tmP.X, Y: tmP.Y, Z: tmP.Z})
			temp := normal.MulV(normal)
			if temp == 0.0 {
				break
			}
			temp = math.Pow(temp, -0.5)
			normal = normal.MulC(temp)
			currentMat = s.Materials[s.Spheres[currentSphere].Material]
		} else if currentPlane != -1 {
			_, _, normal = s.Planes[currentPlane].hitPlane(viewRay, t)
			currentMat = s.Materials[s.Planes[currentPlane].Material]
		} else if currentPolygon != -1 {
			_, _, normal = s.Polygons[currentPolygon].hitPolygon(viewRay, t)
			currentMat = s.Materials[s.Polygons[currentPolygon].Material]
		} else {
			// print("FU")
			break

		}
		// ptHitPoint := Point{viewRay.Start.Add(viewRay.Dir.MulC(t)).X, viewRay.Start.Add(viewRay.Dir.MulC(t)).Y, viewRay.Start.Add(viewRay.Dir.MulC(t)).Z}

		// What is the normal vector at the point of intersection ?
		// It's pretty simple because we're dealing with spheres
		// normal := ptHitPoint.Sub(Vector{s.Spheres[currentSphere].Pos.X, s.Spheres[currentSphere].Pos.Y, s.Spheres[currentSphere].Pos.Z})
		// temp := normal.MulV(normal)
		// if temp == 0.0 {
		// break
		// }

		// temp = 1.0 / math.Sqrt(temp)
		// normal = normal.MulC(temp)

		// currentMat := s.Materials[s.Spheres[currentSphere].Material]

		if currentMat.Bump > 0.0 {
			noiseCoefx := Noise(0.1*ptHitPoint.X, 0.1*ptHitPoint.Y, 0.1*ptHitPoint.Z)
			noiseCoefy := Noise(0.1*ptHitPoint.Y, 0.1*ptHitPoint.Z, 0.1*ptHitPoint.X)
			noiseCoefz := Noise(0.1*ptHitPoint.Z, 0.1*ptHitPoint.X, 0.1*ptHitPoint.Y)

			normal.X = (1.0-currentMat.Bump)*normal.X + currentMat.Bump*noiseCoefx
			normal.Y = (1.0-currentMat.Bump)*normal.Y + currentMat.Bump*noiseCoefy
			normal.Z = (1.0-currentMat.Bump)*normal.Z + currentMat.Bump*noiseCoefz

			temp := normal.MulV(normal)
			if temp == 0.0 {
				break
			}
			temp = math.Pow(temp, -0.5)
			normal = normal.MulC(temp)
		}

		var lightRay Ray
		lightRay.Start = Point{X: ptHitPoint.X, Y: ptHitPoint.Y, Z: ptHitPoint.Z}

		for j := range s.Lights {
			currentLight := s.Lights[j]
			lightRay.Dir = currentLight.Pos.Sub(Vector{X: ptHitPoint.X, Y: ptHitPoint.Y, Z: ptHitPoint.Z})
			fLightProjection := lightRay.Dir.MulV(normal)

			if fLightProjection <= 0.0 {
				continue
			}
			// t := dist.MulV(dist);
			// if  t <= 0.0 {
			//     continue
			// }
			lightDist := lightRay.Dir.MulV(lightRay.Dir)
			temp := lightDist
			temp = math.Pow(temp, -0.5)
			lightRay.Dir = lightRay.Dir.MulC(temp)
			fLightProjection = temp * fLightProjection

			// computation of the shadows
			lightTransmission := 1.0
			t = math.Sqrt(lightDist)
			for i := range s.Spheres {
				hit, _ := s.Spheres[i].hitSphere(lightRay, t)
				if hit {
					lightTransmission *= s.Materials[s.Spheres[i].Material].Transparency
				}
			}
			if lightTransmission > 0 {
				for i := range s.Planes {
					hit, _, _ := s.Planes[i].hitPlane(lightRay, t)
					if hit {
						lightTransmission *= s.Materials[s.Planes[i].Material].Transparency
					}
				}
			}
			if lightTransmission > 0 {
				for i := range s.Polygons {
					hit, _, _ := s.Polygons[i].hitPolygon(lightRay, t)
					if hit {
						lightTransmission *= s.Materials[s.Polygons[i].Material].Transparency
					}
				}
			}
			if lightTransmission > 0 {
				// lambert
				lambert := lightRay.Dir.MulV(normal) * coef * lightTransmission * (1 - currentMat.Transparency)
				noiseCoef := 0.0
				switch currentMat.Type {
				case "checker":
					diffuse := currentMat.Diffuse
					x := math.Floor(ptHitPoint.X / currentMat.CheckerSize)
					z := math.Floor(ptHitPoint.Z / currentMat.CheckerSize)
					if math.Mod(x+z, 2) != 0 {
						diffuse = currentMat.Diffuse2
					}
					output.Red += lambert * currentLight.Color.Red * diffuse[0]
					output.Green += lambert * currentLight.Color.Green * diffuse[1]
					output.Blue += lambert * currentLight.Color.Blue * diffuse[2]

				case "turbulence":

					for level := 1.0; level < 10.0; level++ {
						noiseCoef += (1.0 / level) * math.Abs(Noise(float64(level)*0.05*ptHitPoint.X, float64(level)*0.05*ptHitPoint.Y, float64(level)*0.05*ptHitPoint.Z))
					}
					output.Red += coef * (lambert * currentLight.Intensity[0]) * (noiseCoef*currentMat.Diffuse[0] + (1.0-noiseCoef)*currentMat.Diffuse2[0])
					output.Green += coef * (lambert * currentLight.Intensity[1]) * (noiseCoef*currentMat.Diffuse[1] + (1.0-noiseCoef)*currentMat.Diffuse2[1])
					output.Blue += coef * (lambert * currentLight.Intensity[2]) * (noiseCoef*currentMat.Diffuse[2] + (1.0-noiseCoef)*currentMat.Diffuse2[2])

				case "marble":

					for level := 1.0; level < 10.0; level++ {
						noiseCoef += (1.0 / level) * math.Abs(Noise(float64(level)*0.05*ptHitPoint.X, float64(level)*0.05*ptHitPoint.Y, float64(level)*0.05*ptHitPoint.Z))
					}
					noiseCoef = 0.5*math.Sin((ptHitPoint.X+ptHitPoint.Y)*0.05+noiseCoef) + 0.5
					output.Red += coef * (lambert * currentLight.Intensity[0]) * (noiseCoef*currentMat.Diffuse[0] + (1.0-noiseCoef)*currentMat.Diffuse2[0])
					output.Green += coef * (lambert * currentLight.Intensity[1]) * (noiseCoef*currentMat.Diffuse[1] + (1.0-noiseCoef)*currentMat.Diffuse2[1])
					output.Blue += coef * (lambert * currentLight.Intensity[2]) * (noiseCoef*currentMat.Diffuse[2] + (1.0-noiseCoef)*currentMat.Diffuse2[2])

				default:

					output.Red += lambert * currentLight.Color.Red * currentMat.Color.Red
					output.Green += lambert * currentLight.Color.Green * currentMat.Color.Green
					output.Blue += lambert * currentLight.Color.Blue * currentMat.Color.Blue

				}
				// output.Red += lambert * currentLight.Color.Red * currentMat.Color.Red
				// output.Green += lambert * currentLight.Color.Green * currentMat.Color.Green
				// output.Blue += lambert * currentLight.Color.Blue * currentMat.Color.Blue

				fViewProjection := viewRay.Dir.MulV(normal)
				blinnDir := lightRay.Dir.Sub(viewRay.Dir)
				temp = blinnDir.MulV(blinnDir)
				if temp != 0.0 {
					blinn := math.Pow(temp, -0.5) * math.Max(fLightProjection-fViewProjection, 0.0)
					blinn = coef * lightTransmission * math.Pow(blinn, currentMat.Power)
					output.Red += blinn * currentMat.Specular[0] * currentLight.Intensity[0]
					output.Green += blinn * currentMat.Specular[1] * currentLight.Intensity[1]
					output.Blue += blinn * currentMat.Specular[2] * currentLight.Intensity[2]
				}
			}
		}

		reflection := currentMat.Reflection
		if currentMat.Transparency > 0 && reflection < 1 {
			direction, ok := refract(viewRay.Dir, normal, currentMat.RefractiveIndex)
			if ok {
				transmitted := Ray{Start: Point{X: ptHitPoint.X, Y: ptHitPoint.Y, Z: ptHitPoint.Z}, Dir: direction}
				weight := coef * currentMat.Transparency * (1 - reflection)
				output.AddEq(addRayFromDepth(transmitted, s, level+1).MulC(weight))
			} else {
				reflection += currentMat.Transparency * (1 - reflection)
			}
		}

		// We iterate on the next reflection
		coef *= reflection
		reflect := 2.0 * viewRay.Dir.MulV(normal)
		viewRay.Start = Point{X: ptHitPoint.X, Y: ptHitPoint.Y, Z: ptHitPoint.Z}
		viewRay.Dir = viewRay.Dir.Sub(normal.MulC(reflect))

		level++
	}
	if coef > 0.0 && level < 10 {
		output.AddEq(s.CM.ReadRay(viewRay).MulC(coef))
		// println("coef")
	}
	return output
}

func AutoExposure(s *Scene) float64 {
	const accumulationSize = 16.0
	exposure := -1.0
	scale := math.Max(float64(s.Image.Width), float64(s.Image.Height))

	scale /= accumulationSize

	mediumPoint := 0.0
	mediumPointWeight := 1.0 / (accumulationSize * accumulationSize)
	for y := 0; float64(y) < accumulationSize; y++ {
		for x := 0; float64(x) < accumulationSize; x++ {
			viewRay := Ray{Point{X: float64(x) * scale, Y: float64(y) * scale, Z: -1000}, Vector{X: 0, Y: 0, Z: 1}}
			currentColor := addRay(viewRay, s)
			luminance := 0.2126*currentColor.Red + 0.715160*currentColor.Green + 0.072169*currentColor.Blue
			mediumPoint = mediumPoint + mediumPointWeight*(luminance*luminance)
		}
	}

	mediumLuminance := math.Sqrt(mediumPoint)

	if mediumLuminance > 0.0 {
		exposure = math.Log(0.5) / mediumLuminance
	}

	return exposure
}

func DrawWorker(s *Scene, img *image.RGBA64, rect chan image.Rectangle, quit chan int) {

	for r := range rect {
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {

				// red, green, blue := 0.0,0.0,0.0;

				output := ColorV{Red: 0.0, Green: 0.0, Blue: 0.0}
				for fragmentx := float64(x); fragmentx < float64(x)+1.0; fragmentx += 0.5 {
					for fragmenty := float64(y); fragmenty < float64(y)+1.0; fragmenty += 0.5 {
						sampleRatio := 0.25
						viewRay := Ray{Point{X: fragmentx, Y: fragmenty, Z: -2000.0}, Vector{X: 0.0, Y: 0.0, Z: 1.0}}
						temp := addRay(viewRay, s)
						// pseudo photo exposure

						temp.Blue = (1.0 - math.Exp(temp.Blue*s.Exposure))
						temp.Red = (1.0 - math.Exp(temp.Red*s.Exposure))
						temp.Green = (1.0 - math.Exp(temp.Green*s.Exposure))

						output.AddEq(temp.MulC(sampleRatio))
					}
				}
				c := color.RGBA64{min16(output.Red), min16(output.Green), min16(output.Blue), 65535}
				img.Set(x, y, c)
			}
		}
	}
	quit <- 1
}

func Draw(s *Scene) *image.RGBA64 {
	rect := image.Rect(0, 0, s.Image.Width, s.Image.Height)
	img := image.NewRGBA64(rect)
	N := runtime.NumCPU()
	rChan := make(chan image.Rectangle)
	qChan := make(chan int, N)
	s.CM.Exposure = 3.0
	s.Exposure = AutoExposure(s)

	fmt.Println("Running on ", N, " cores!")
	for i := 0; i < N; i++ {
		go DrawWorker(s, img, rChan, qChan)
	}

	// distribute image rectangles to workers
	// (line by line)
	x := img.Bounds().Dx()
	for y := 0; y < img.Bounds().Dy(); y++ {
		rChan <- image.Rect(0, y, x, y+1)
	}
	close(rChan)

	for i := 0; i < N; i++ {
		<-qChan
	}
	return img

}
