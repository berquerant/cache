package cache_test

import (
	"testing"

	"github.com/berquerant/cache"
)

func TestSingle(t *testing.T) {
	runner := &testRunner[int, string]{
		source: &testStringIntSource{},
		newCache: func(x cache.Source[int, string]) (cache.Cache[int, string], error) {
			return cache.NewSingle(x)
		},
		cases: []*testcase[int, string]{
			{
				title:     "1st miss(1)",
				arg:       1,
				wantArgs:  []int{1},
				wantValue: "1",
			},
			{
				title:     "1st hit(1)",
				arg:       1,
				wantArgs:  []int{1},
				wantValue: "1",
			},
			{
				title:    "source error",
				arg:      -1,
				wantArgs: []int{1},
				wantErr:  errTestStringIntSourceNegative,
			},
			{
				title:     "2nd miss(2)",
				arg:       2,
				wantArgs:  []int{1, 2},
				wantValue: "2",
			},
		},
	}

	t.Run("scenario", runner.test)

	t.Run("zero value key", func(t *testing.T) {
		src := &testStringIntSource{}
		c, err := cache.NewSingle(src.Call)
		if err != nil {
			t.Fatal(err)
		}

		got, err := c.Get(0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Errorf("want %q, got %q", "0", got)
		}
		equalSlice(t, []int{0}, src.GetArgs(), "args after first Get(0)")
		if c.Hit() != 0 || c.Miss() != 1 || c.Size() != 1 {
			t.Errorf("unexpected stat after first Get(0): hit=%d miss=%d size=%d", c.Hit(), c.Miss(), c.Size())
		}

		got, err = c.Get(0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Errorf("want %q, got %q", "0", got)
		}
		equalSlice(t, []int{0}, src.GetArgs(), "args after second Get(0)")
		if c.Hit() != 1 || c.Miss() != 1 || c.Size() != 1 {
			t.Errorf("unexpected stat after second Get(0): hit=%d miss=%d size=%d", c.Hit(), c.Miss(), c.Size())
		}
	})

	randomRunner := &randomTestRunner{
		n:        256,
		minValue: 0,
		maxValue: 10,
		newCache: func(f cache.Source[int, int]) (cache.Cache[int, int], error) {
			return cache.NewSingle(f)
		},
	}

	t.Run("random", randomRunner.test)
}
