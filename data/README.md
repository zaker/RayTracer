# Example scenes

Render the checkerboard, spheres, and angled mirror scene with:

```sh
go run . -f data/sceneChessboard.json
```

The image is written to `out/ChessboardRefracted.png`. The floor uses a `checker`
material: `Diffuse` and `Diffuse2` set the alternating colors, and
`CheckerSize` sets the square size in world units on the X/Z plane.

The golden sphere uses `Transparency` (0 is opaque, 1 is transparent) and a
`RefractiveIndex` of 1.5 for glass. An omitted or zero refractive index defaults
to 1 (no bending); other supported values are at least 1. Refraction assumes
each surface separates its material from air, so nested or overlapping
refractive objects are not supported. Transparent objects also let some light
through their shadows, without refracting shadow rays.
