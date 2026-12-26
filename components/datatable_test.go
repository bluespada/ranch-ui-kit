package components

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bluespada/ranch"
)

type dtRow struct {
	Name string
	N    int
}

func dtColumns() []DataTableColumn[dtRow] {
	return []DataTableColumn[dtRow]{
		{
			Title: "NAME",
			Less:  func(a, b dtRow) bool { return a.Name < b.Name },
			Cell:  func(r dtRow, _ int) ranch.Element { return ranch.Text{Child: r.Name} },
		},
		{
			Title: "N",
			Less:  func(a, b dtRow) bool { return a.N < b.N },
			Cell:  func(r dtRow, _ int) ranch.Element { return ranch.Text{Child: fmt.Sprintf("%d", r.N)} },
		},
	}
}

func TestDataTableSortsColumns(t *testing.T) {
	table := DataTable[dtRow]{
		Columns:    dtColumns(),
		Rows:       []dtRow{{"b", 2}, {"a", 1}, {"c", 3}},
		SortColumn: 1,
	}
	if got := table.Sorted(); got[0].N != 1 || got[2].N != 3 {
		t.Fatalf("Sorted() = %+v, want N ascending", got)
	}
	table.SortDesc = true
	if got := table.Sorted(); got[0].N != 3 || got[2].N != 1 {
		t.Fatalf("Sorted() = %+v, want N descending", got)
	}
	table.SortColumn = -1
	if got := table.Sorted(); got[0].Name != "b" {
		t.Fatalf("Sorted() = %+v, want source order without a sort column", got)
	}
}

func TestDataTableRendersHeaderRowsAndPager(t *testing.T) {
	table := DataTable[dtRow]{
		Columns:  dtColumns(),
		Rows:     []dtRow{{"alpha", 1}, {"beta", 2}, {"gamma", 3}},
		PageSize: 2,
	}
	screen := renderElement(t, table)
	for _, want := range []string{"NAME", "alpha", "beta", "1-2 of 3", "1 / 2", "›"} {
		if !strings.Contains(screen, want) {
			t.Fatalf("screen = %q, want %q", screen, want)
		}
	}
	if strings.Contains(screen, "gamma") {
		t.Fatalf("screen = %q, want gamma off the first page", screen)
	}
}
