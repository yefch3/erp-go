package httpapi

import (
	"math/big"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type listOrder struct{ field, direction, locale string }

func queryOrder(r *http.Request) listOrder {
	q := r.URL.Query()
	return listOrder{q.Get("sort_by"), q.Get("sort_dir"), q.Get("sort_locale")}
}

func firstLabel(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

type sortValue struct {
	text    string
	number  *big.Rat
	instant time.Time
}

func labelValue(s string) sortValue {
	s = strings.TrimSpace(s)
	if s == "—" {
		s = ""
	}
	return sortValue{text: s}
}
func amountValue(s string) sortValue {
	v := labelValue(s)
	if len(v.text) <= 80 && strings.Trim(v.text, "0123456789.+-") == "" {
		v.number, _ = new(big.Rat).SetString(v.text)
	}
	return v
}
func dateValue(s string) sortValue {
	v := labelValue(s)
	v.instant, _ = time.Parse(time.RFC3339Nano, v.text)
	return v
}
func workflowValue(s string, states string) sortValue {
	if s == "" {
		return sortValue{}
	}
	rank := slices.Index(strings.Fields(states), s)
	if rank < 0 {
		return labelValue("999 " + s)
	}
	return labelValue(strconv.Itoa(rank))
}

func orderCompare(o listOrder) func(sortValue, sortValue) int {
	lang := language.Chinese
	switch o.locale {
	case "es":
		lang = language.Spanish
	case "en":
		lang = language.English
	}
	c := collate.New(lang, collate.Numeric, collate.IgnoreCase)
	return func(a, b sortValue) int {
		if a.text == "" || b.text == "" {
			return strings.Compare(b.text, a.text)
		}
		if o.direction == "desc" {
			a, b = b, a
		}
		if a.number != nil && b.number != nil {
			return a.number.Cmp(b.number)
		}
		if !a.instant.IsZero() && !b.instant.IsZero() {
			return a.instant.Compare(b.instant)
		}
		return c.CompareString(a.text, b.text)
	}
}

type orderFields[T any] map[string]func(T) sortValue

// Reuse the authorized, filtered RPC, including fields enriched by the service.
// The default order always needs just one RPC. For explicit sorting keep only
// the requested prefix between batches, including ties in original list order.
func sortedList[T, R any](o listOrder, page, size int32, fields orderFields[T],
	fetch func(int32, int32) (R, error), rows func(R) ([]T, int64), set func(R, []T)) (R, error) {
	var zero R
	if o.field == "" {
		return fetch(page, size)
	}
	key, ok := fields[o.field]
	if !ok || (o.direction != "asc" && o.direction != "desc") || size > 200 {
		return zero, status.Error(codes.InvalidArgument, "invalid sort or page size")
	}
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 100
	}
	start := int64(page-1) * int64(size)
	end := start + int64(size)
	type entry struct {
		row   T
		value sortValue
	}
	var entries []entry
	compare := orderCompare(o)
	cmp := func(a, b entry) int { return compare(a.value, b.value) }
	var first R
	var seen, total int64
	for batch := int32(1); ; batch++ {
		response, err := fetch(batch, 100)
		if err != nil {
			return zero, err
		}
		data, count := rows(response)
		if batch == 1 {
			first = response
			total = count
		}
		if start >= total {
			set(first, []T{})
			return first, nil
		}
		if count != total || len(data) == 0 {
			return zero, status.Error(codes.Aborted, "list changed, refresh and retry")
		}
		for _, row := range data {
			entries = append(entries, entry{row, key(row)})
		}
		seen += int64(len(data))
		if seen >= total {
			break
		}
		if int64(len(entries)) >= end*2 {
			slices.SortStableFunc(entries, cmp)
			clear(entries[end:])
			entries = entries[:end]
		}
	}
	slices.SortStableFunc(entries, cmp)
	result := make([]T, 0, size)
	for _, e := range entries[start:min(end, int64(len(entries)))] {
		result = append(result, e.row)
	}
	set(first, result)
	return first, nil
}
