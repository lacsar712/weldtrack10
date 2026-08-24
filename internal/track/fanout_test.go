package track

import (
	"errors"
	"strings"
	"testing"
)

func TestFanoutMark_AllBranchesSucceed_DoneAndNoErr(t *testing.T) {
	done, err := FanoutMark([]string{"A", "B", "C"}, func(string) error { return nil })
	if !done || err != nil {
		t.Fatalf("want done=true err=nil, got done=%v err=%v", done, err)
	}
}

func TestFanoutMark_NoTargets(t *testing.T) {
	done, err := FanoutMark(nil, func(string) error { return nil })
	if !done || err != nil {
		t.Fatalf("want done=true err=nil for empty targets, got done=%v err=%v", done, err)
	}
}

func TestFanoutMark_SingleBranchFailure_DoneFalse(t *testing.T) {
	// B枪 L3 fails while A and C succeed: a single-branch fault must clear
	// done so the batch cannot report 全线焊完, and must name that branch.
	fn := func(tgt string) error {
		if tgt == "B-L3" {
			return errors.New("L3 weld open")
		}
		return nil
	}
	done, err := FanoutMark([]string{"A", "B-L3", "C"}, fn)
	if done {
		t.Fatalf("done must be false when a branch failed, got done=true err=%v", err)
	}
	if err == nil {
		t.Fatalf("expected error for failed branch, got nil")
	}
	if !strings.Contains(err.Error(), "L3 weld open") {
		t.Fatalf("err must carry underlying branch cause, got: %v", err)
	}
	if !strings.Contains(err.Error(), "B-L3") {
		t.Fatalf("err must name the failing branch, got: %v", err)
	}
}

func TestFanoutMark_MultipleBranchFailures_RecordsAllNotJustFirst(t *testing.T) {
	// Two branches fail: previously only the first was kept; both must be recorded.
	fn := func(tgt string) error {
		if tgt == "B-L3" || tgt == "D-L2" {
			return errors.New("weld open")
		}
		return nil
	}
	done, err := FanoutMark([]string{"A", "B-L3", "C", "D-L2"}, fn)
	if done {
		t.Fatalf("done must be false when branches failed, got done=true")
	}
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	msg := err.Error()
	if !strings.Contains(msg, "B-L3") || !strings.Contains(msg, "D-L2") {
		t.Fatalf("err must list both failing branches, got: %v", msg)
	}
	if !strings.Contains(msg, "2/4") {
		t.Fatalf("err must report branch count 2/4, got: %v", msg)
	}
}

func TestFanoutMark_FirstErrorUnwrapChain(t *testing.T) {
	// The first branch error must remain reachable via errors.Is/As through the
	// wrapper, so downstream classification (ClassifyOutcome) still works.
	sentinel := errors.New("sentinel weld fault")
	done, err := FanoutMark([]string{"A", "B"}, func(tgt string) error {
		if tgt == "B" {
			return sentinel
		}
		return nil
	})
	if done {
		t.Fatalf("done must be false")
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("errors.Is must reach underlying branch cause, got: %v", err)
	}
}
