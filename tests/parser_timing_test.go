package tests_test

import (
	"sort"
	"testing"
	"time"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/golang"
)

const timingGoSource = `package timing

import (
	"database/sql"
	"fmt"
)

type Store struct { db *sql.DB }

func source(input string) string { return "select * from users where name = '" + input + "'" }

func (s *Store) Query(input string) ([]string, error) {
	query := source(input)
	rows, err := s.db.QueryContext(nil, query)
	if err != nil { return nil, err }
	defer rows.Close()
	var result []string
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil { return nil, err }
		result = append(result, fmt.Sprintf("%s", value))
	}
	return result, nil
}

func handle(store *Store, input string) string {
	values, err := store.Query(input)
	if err != nil { return err.Error() }
	return fmt.Sprint(values)
}
`

// TestGoParserStageTiming reports aggregate parser stage costs for a fixed Go source sample.
func TestGoParserStageTiming(t *testing.T) {
	const runs = 5
	extractor := golang.NewGoExtractor()
	totals := make(map[basetypes.StageID]time.Duration)
	var parserTotal time.Duration

	for i := 0; i < runs; i++ {
		result, err := extractor.Extract("timing.go", []byte(timingGoSource), nil)
		if err != nil {
			t.Fatal(err)
		}
		if result.Timing.Total <= 0 || len(result.Timing.Stages) == 0 {
			t.Fatal("parser timing is empty")
		}
		parserTotal += result.Timing.Total
		for _, stage := range result.Timing.Stages {
			totals[stage.ID] += stage.Elapsed
		}
	}

	type stageCost struct {
		id      basetypes.StageID
		elapsed time.Duration
	}
	costs := make([]stageCost, 0, len(totals))
	for id, elapsed := range totals {
		costs = append(costs, stageCost{id: id, elapsed: elapsed})
	}
	sort.SliceStable(costs, func(i, j int) bool {
		return costs[i].elapsed > costs[j].elapsed
	})

	t.Logf("parser stage timing: runs=%d total=%s", runs, parserTotal)
	for rank, cost := range costs {
		percentage := float64(cost.elapsed) / float64(parserTotal) * 100
		t.Logf("rank=%d stage=%s elapsed=%s share=%.2f%%", rank+1, cost.id, cost.elapsed, percentage)
	}
	if len(costs) == 0 || costs[0].elapsed <= 0 {
		t.Fatal("parser stage timing has no positive stage")
	}
}
