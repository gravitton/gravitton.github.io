//lint:file-ignore U1000 benchmark results go to sinks that are never read, so the compiler keeps the work

package main

import (
	stderrors "errors"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"slices"
	"sync"
	"testing"

	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

const runs = 5

var ErrAssetMissing = errors.Sentinel("asset missing")

var disk = map[string]bool{
	"hero.png":    true,
	"enemy.png":   true,
	"music.ogg":   true,
	"jump.wav":    true,
	"font.ttf":    true,
	"level3.json": true,
}

var assets = []string{
	"tiles.png", "hero.png", "enemy.png", "coin.png", "music.ogg",
	"jump.wav", "hit.wav", "font.ttf", "level3.json", "sky.png",
}

func main() {
	plain()
	start()
	retry()
	update()
	collected()
	logged()
	cost()
}

func load(name string) error {
	if !disk[name] {
		return errors.Wrap(ErrAssetMissing).WithField("asset", name)
	}

	return nil
}

func loadLevel(level int) error {
	if err := load("tiles.png"); err != nil {
		return errors.Newf("load level %d: %w", level, err)
	}

	return nil
}

func openLevel(level int) error {
	if err := load("tiles.png"); err != nil {
		return errors.Newf("load level %d", level).WithCause(err)
	}

	return nil
}

func start() {
	err := loadLevel(3)
	fmt.Println("the same error with gravitton/errors, its message:")
	fmt.Printf("  %v\n", err)
	fmt.Println("and printed in full:")
	fmt.Printf("%+v\n", err)

	outer, _ := errors.AsType[*errors.Error](err)
	fmt.Println("the sentinel and the fields through the chain:")
	fmt.Println("  errors.Is(err, ErrAssetMissing):", errors.Is(err, ErrAssetMissing))
	fmt.Println("  the fields of the outer error:", maps.Collect(outer.Fields()))
	fmt.Println("  the fields of every error in the tree:", fieldsOf(err))
}

func retry() {
	caused := openLevel(3)
	fmt.Println("the asset as a cause, printed in full:")
	fmt.Printf("%+v\n", caused)
	fmt.Println("  errors.Is(caused, ErrAssetMissing):", errors.Is(caused, ErrAssetMissing))
}

func fieldsOf(err error) map[string]any {
	fields := map[string]any{}
	var walk func(err error)
	walk = func(err error) {
		if detail, ok := err.(*errors.Error); ok {
			for key, value := range detail.Fields() {
				fields[key] = value
			}
		}
		switch unwrapped := err.(type) {
		case interface{ Unwrap() []error }:
			for _, inner := range unwrapped.Unwrap() {
				walk(inner)
			}
		case interface{ Unwrap() error }:
			if inner := unwrapped.Unwrap(); inner != nil {
				walk(inner)
			}
		}
	}
	walk(err)

	return fields
}

func update() {
	defer func() {
		caught := recover().(error)
		fmt.Println("a panic of geometry caught in a recover:")
		fmt.Println("  errors.Is(caught, geom.ErrDivisionByZero):", errors.Is(caught, geom.ErrDivisionByZero))
		fmt.Printf("  without a stack: %+v\n", caught)
		wrapped := errors.Wrap(caught).WithField("entity", 42)
		fmt.Printf("  wrapped, with a field: %+v\n", wrapped)
		fmt.Println("  errors.Is(wrapped, geom.ErrDivisionByZero):", errors.Is(wrapped, geom.ErrDivisionByZero))
	}()

	geom.Vec(1.0, 2.0).Divide(0)
}

func collected() {
	errs := errors.NewMulti()
	var wg sync.WaitGroup

	for _, name := range assets {
		wg.Go(func() {
			errs.Add(load(name))
		})
	}

	wg.Wait()
	failed := errs.ErrorOrNil()
	fmt.Println("ten assets loaded at once:")
	fmt.Println("  errors collected:", len(failed.(*errors.MultiError).Unwrap()))
	fmt.Printf("  the collection: %q\n", failed.Error())
	fmt.Println("  errors.Is(failed, ErrAssetMissing):", errors.Is(failed, ErrAssetMissing))
	fmt.Println("  the missing assets:", missingOf(failed))
	fmt.Println("  an empty collection:", errors.NewMulti().ErrorOrNil())
}

func missingOf(failed error) []string {
	var names []string
	for _, err := range failed.(*errors.MultiError).Unwrap() {
		value, _ := fieldsOf(err)["asset"].(string)
		names = append(names, value)
	}
	slices.Sort(names)

	return names
}

func logged() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, attr slog.Attr) slog.Attr {
			if attr.Key == slog.TimeKey {
				return slog.Attr{}
			}

			return attr
		},
	}))
	fmt.Println("the same error logged by slog:")
	logger.Error("level failed", "err", loadLevel(3))
	logger.Error("level failed", "err", openLevel(3))
}

var sinkError error

func cost() {
	plain := stderrors.New("plain")
	wrapped := errors.New("wrapped")
	fmt.Printf("what an error costs, the median of %d runs:\n", runs)
	for _, m := range []struct {
		name string
		run  func()
	}{
		{"stdlib errors.New", func() {
			sinkError = stderrors.New("boom")
		}},
		{"errors.New, a stack trace", func() {
			sinkError = errors.New("boom")
		}},
		{"errors.Wrap of a plain error", func() {
			sinkError = errors.Wrap(plain)
		}},
		{"errors.Wrap of an *Error", func() {
			sinkError = errors.Wrap(wrapped)
		}},
		{"WithField on an *Error", func() {
			sinkError = wrapped.WithField("id", 1)
		}},
		{"loadLevel, two wraps, and Is", func() {
			sinkError = nil
			if errors.Is(loadLevel(1), ErrAssetMissing) {
				sinkError = plain
			}
		}},
	} {
		allocs := testing.AllocsPerRun(100, m.run)
		fmt.Printf("  %-30s %7.0f ns, %g allocations\n", m.name, median(m.run), allocs)
	}
}

func median(run func()) float64 {
	times := make([]float64, runs)
	for i := range times {
		result := testing.Benchmark(func(b *testing.B) {
			for b.Loop() {
				run()
			}
		})
		times[i] = float64(result.T.Nanoseconds()) / float64(result.N)
	}
	slices.Sort(times)

	return times[runs/2]
}
