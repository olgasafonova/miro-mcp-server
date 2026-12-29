package miro

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
)

// A grid goes to Miro in batches of 20. What Miro refuses must show.

// gridOf returns arguments for a grid of n stickies in five columns.
func gridOf(n int) CreateStickyGridArgs {
	return CreateStickyGridArgs{BoardID: "b1", Contents: slices.Repeat([]string{"x"}, n), Columns: 5}
}

// created is Miro's answer to a batch of n items.
func created(n int) string {
	return `{"data":[` + strings.Join(slices.Repeat([]string{`{"id":"1"}`}, n), ",") + `]}`
}

func TestCreateStickyGrid_NothingCreatedIsAnError(t *testing.T) {
	c, _ := newFakeMiro(t, always(http.StatusForbidden, `{"code":"2.0301","message":"no write access"}`))

	got, err := c.CreateStickyGrid(context.Background(), gridOf(25))

	wantErr(t, err, "none of the 25 stickies")
	wantErr(t, err, "no write access")
	if got.Created != 0 || got.Message != "" {
		t.Errorf("got %+v next to the error, want an empty result", got)
	}
}

func TestCreateStickyGrid_NamesTheStickiesThatFailed(t *testing.T) {
	batches := 0
	c, _ := newFakeMiro(t, func(sentRequest) (int, string) {
		batches++
		if batches == 2 {
			return http.StatusForbidden, `{"code":"2.0301","message":"no write access"}`
		}
		return http.StatusOK, created(20)
	})

	got, err := c.CreateStickyGrid(context.Background(), gridOf(23))
	if err != nil {
		t.Fatal(err)
	}

	if want := "Created 20 of 23 stickies in 5x5 grid. The others are in failed_items"; got.Message != want {
		t.Errorf("message is %q, want %q", got.Message, want)
	}
	failed := make([]int, 0, len(got.FailedItems))
	for _, f := range got.FailedItems {
		failed = append(failed, f.Index)
	}
	if want := []int{20, 21, 22}; !slices.Equal(failed, want) {
		t.Errorf("failed positions are %v, want %v", failed, want)
	}
}

func TestCreateStickyGrid_KeepsTheOrderOfTheBatches(t *testing.T) {
	answers := []string{created(20), `{"data":[{"id":"last"}]}`}
	c, _ := newFakeMiro(t, func(sentRequest) (int, string) {
		answer := answers[0]
		answers = answers[1:]
		return http.StatusOK, answer
	})

	got, err := c.CreateStickyGrid(context.Background(), gridOf(21))
	if err != nil {
		t.Fatal(err)
	}

	if want := append(slices.Repeat([]string{"1"}, 20), "last"); !slices.Equal(got.ItemIDs, want) {
		t.Errorf("got IDs %v, want %v", got.ItemIDs, want)
	}
	if want := "Created 21 stickies in 5x5 grid"; got.Message != want {
		t.Errorf("message is %q, want %q", got.Message, want)
	}
	if len(got.FailedItems) != 0 {
		t.Errorf("got failures %+v, want none", got.FailedItems)
	}
}
