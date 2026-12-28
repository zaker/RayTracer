package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"runtime/pprof"

	"github.com/zaker/rayTracer/rayTracer"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) (err error) {
	flags := flag.NewFlagSet("raytracer", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {
		fmt.Fprintln(os.Stderr, `Usage: raytracer -f "scene file" [-cpuprofile file]`)
	}

	sceneFile := flags.String("f", "", "scene configuration file")
	cpuProfile := flags.String("cpuprofile", "", "write CPU profile to file")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *sceneFile == "" {
		return errors.New("a scene file is required (use -f)")
	}

	if *cpuProfile != "" {
		profile, err := os.Create(*cpuProfile)
		if err != nil {
			return fmt.Errorf("create CPU profile: %w", err)
		}
		if err := pprof.StartCPUProfile(profile); err != nil {
			if closeErr := profile.Close(); closeErr != nil {
				return errors.Join(fmt.Errorf("start CPU profile: %w", err), closeErr)
			}
			return fmt.Errorf("start CPU profile: %w", err)
		}
		defer func() {
			pprof.StopCPUProfile()
			err = errors.Join(err, profile.Close())
		}()
	}

	scene, err := rayTracer.NewScene(*sceneFile)
	if err != nil {
		return err
	}
	rendered := rayTracer.Draw(scene)
	if err := os.MkdirAll("out", 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if err := writePNG(filepath.Join("out", scene.Name+".png"), rendered); err != nil {
		return err
	}
	return nil
}

func writePNG(filename string, img image.Image) (err error) {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("create image %q: %w", filename, err)
	}
	defer func() {
		err = errors.Join(err, file.Close())
	}()
	if err := png.Encode(file, img); err != nil {
		return fmt.Errorf("encode image %q: %w", filename, err)
	}
	return nil
}
