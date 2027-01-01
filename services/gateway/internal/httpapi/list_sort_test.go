package httpapi

import (
	"slices"
	"testing"
)

func TestListSort(t *testing.T) {
	type page struct{ rows []string }
	data := []string{"", "10", "2", "-5", "2.00", "1.01", "100.99"}
	for _, tc := range []struct {
		dir  string
		p    int32
		want []string
	}{
		{"asc", 1, []string{"-5", "1.01", "2"}},
		{"asc", 2, []string{"2.00", "10", "100.99"}},
		{"desc", 1, []string{"100.99", "10", "2"}},
		{"desc", 3, []string{""}},
		{"desc", 4, []string{}},
	} {
		got, err := sortedList(listOrder{"amount", tc.dir, "zh"}, tc.p, 3, orderFields[string]{"amount": amountValue}, func(p, n int32) (*page, error) {
			offset := int(p-1) * 2
			return &page{data[offset:min(offset+2, len(data))]}, nil
		}, func(p *page) ([]string, int64) { return p.rows, int64(len(data)) }, func(p *page, v []string) { p.rows = v })
		if err != nil || !slices.Equal(got.rows, tc.want) {
			t.Fatalf("sort %v: got %v, %v", tc, got, err)
		}
	}
	cmp := orderCompare(listOrder{"name", "asc", "zh"})
	for _, pair := range [][2]string{{"A2", "A10"}, {"安", "张"}, {"张", ""}} {
		if cmp(labelValue(pair[0]), labelValue(pair[1])) >= 0 {
			t.Errorf("wrong order %v", pair)
		}
	}
}
