package app

import "testing"

func TestReimbursementLineTotals(t *testing.T) {
	in := TravelReimbursementInput{Purpose: "test", Currency: "CNY", PaymentAccount: "test", Amount: "1", Lines: []ReimbursementLine{
		{Key: "a", Date: "2026-12-08", Origin: "A", Destination: "B", Toll: "183", Fuel: "252", Subtotal: "1"},
		{Key: "b", Date: "2026-11-30", Origin: "C", Destination: "D", Other: "28.50"},
	}}
	if err := validateTravelInput(&in); err != nil || in.Amount != "463.50" || in.Lines[0].Subtotal != "435.00" || in.Origin != "C" || in.Destination != "B" || in.TripStart != "2026-11-30" {
		t.Fatalf("%+v %v", in, err)
	}
	in.ExpenseType = "OFFICE_SUPPLIES"
	in.Lines = []ReimbursementLine{{Key: "x", Date: "2026-12-01", Item: "paper", Quantity: "3", Price: "0.10", Toll: "50"}}
	if err := validateTravelInput(&in); err != nil || in.Amount != "0.30" || in.Lines[0].Toll != "" {
		t.Fatalf("%+v %v", in, err)
	}
	in.ExpenseType = "OTHER"
	in.Lines[0].Other = "136"
	if err := validateTravelInput(&in); err != nil || in.Amount != "136.00" {
		t.Fatalf("%+v %v", in, err)
	}
	for _, v := range []string{"", "0", "-1", "0.001", "1e5"} {
		in.Lines[0].Other = v
		if validateTravelInput(&in) == nil {
			t.Fatalf("accepted %q", v)
		}
	}
	in.Lines[0].Other = "1"
	in.Lines = append(in.Lines, in.Lines[0])
	if validateTravelInput(&in) == nil {
		t.Fatal("accepted duplicate line key")
	}
}
