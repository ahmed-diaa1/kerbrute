package cmd

import "testing"

func TestResolveSprayPasswordFromArgs(t *testing.T) {
	got, err := resolveSprayPassword([]string{"users.txt", "Summer2026!"}, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "Summer2026!" {
		t.Errorf("password = %q", got)
	}
}

func TestResolveSprayPasswordStartingWithDash(t *testing.T) {
	// reached through "passwordspray ... users.txt -- -Summer2026!"
	got, err := resolveSprayPassword([]string{"users.txt", "-Summer2026!"}, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "-Summer2026!" {
		t.Errorf("password = %q", got)
	}
}

func TestResolveSprayPasswordFromFlag(t *testing.T) {
	got, err := resolveSprayPassword([]string{"users.txt"}, "-Summer2026!")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "-Summer2026!" {
		t.Errorf("password = %q", got)
	}
}

func TestResolveSprayPasswordFlagWins(t *testing.T) {
	got, err := resolveSprayPassword([]string{"users.txt", "positional"}, "fromflag")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "fromflag" {
		t.Errorf("password = %q", got)
	}
}

func TestResolveSprayPasswordMissing(t *testing.T) {
	if _, err := resolveSprayPassword([]string{"users.txt"}, ""); err == nil {
		t.Fatal("expected an error when no password is given")
	}
}

func TestResolveSprayPasswordTooManyArgs(t *testing.T) {
	if _, err := resolveSprayPassword([]string{"users.txt", "a", "b"}, ""); err == nil {
		t.Fatal("expected an error for extra positional arguments")
	}
}

func TestPasswordFlagRegistered(t *testing.T) {
	f := passwordSprayCmd.Flags().Lookup("password")
	if f == nil {
		t.Fatal("--password flag is not registered on passwordspray")
	}
	if f.Shorthand != "p" {
		t.Errorf("shorthand = %q, want p", f.Shorthand)
	}
}
