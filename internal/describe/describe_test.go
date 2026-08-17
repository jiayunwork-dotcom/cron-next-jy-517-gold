package describe

import "testing"

func TestDescribeEveryMinute(t *testing.T) {
	got, err := Describe("* * * * *")
	if err != nil {
		t.Fatal(err)
	}
	if got != "Every minute" {
		t.Errorf("Describe = %q, want %q", got, "Every minute")
	}
}

func TestDescribeDailyAt(t *testing.T) {
	got, err := Describe("30 8 * * *")
	if err != nil {
		t.Fatal(err)
	}
	want := "Runs at 08:30 every day"
	if got != want {
		t.Errorf("Describe = %q, want %q", got, want)
	}
}

func TestDescribeWeekdayOnly(t *testing.T) {
	got, err := Describe("0 9 * * mon-fri")
	if err != nil {
		t.Fatal(err)
	}
	want := "Runs at 09:00 on Monday, Tuesday, Wednesday, Thursday and Friday"
	if got != want {
		t.Errorf("Describe = %q, want %q", got, want)
	}
}

func TestDescribeMonthlyWithMonth(t *testing.T) {
	got, err := Describe("15 14 1 * *")
	if err != nil {
		t.Fatal(err)
	}
	want := "Runs at 14:15 on day 1 of the month"
	if got != want {
		t.Errorf("Describe = %q, want %q", got, want)
	}
}

func TestDescribeInvalid(t *testing.T) {
	if _, err := Describe("99 * * * *"); err == nil {
		t.Error("expected error for invalid spec")
	}
}
