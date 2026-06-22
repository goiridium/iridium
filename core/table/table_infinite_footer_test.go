package table

import "testing"

func TestInfiniteScrollingBottomBar(t *testing.T) {
	table := NewTable[groupedActionTestModel](nil).InfiniteScrollingBottomBar()
	if !table.InfiniteScrollingBottomBarBool.StaticValue {
		t.Fatal("expected the infinite scrolling bottom bar to be enabled")
	}

	table.InfiniteScrollingBottomBar(false)
	if table.InfiniteScrollingBottomBarBool.StaticValue {
		t.Fatal("expected the infinite scrolling bottom bar to be disabled")
	}
}
