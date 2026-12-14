package session

import (
	"strings"
	"testing"
)

func TestRealmKeepsDomainCase(t *testing.T) {
	k, err := NewKerbruteSession(KerbruteSessionOptions{
		Domain:           "corp.Example.com",
		DomainController: "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("NewKerbruteSession: %v", err)
	}
	if k.Realm != "corp.Example.com" {
		t.Errorf("realm = %q, want %q", k.Realm, "corp.Example.com")
	}
	if !strings.Contains(k.ConfigString, "default_realm = corp.Example.com") {
		t.Errorf("krb5 config does not carry the realm as typed:\n%s", k.ConfigString)
	}
}

func TestRealmOverride(t *testing.T) {
	k, err := NewKerbruteSession(KerbruteSessionOptions{
		Domain:           "corp.example.com",
		Realm:            "AD.EXAMPLE.COM",
		DomainController: "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("NewKerbruteSession: %v", err)
	}
	if k.Realm != "AD.EXAMPLE.COM" {
		t.Errorf("realm = %q, want %q", k.Realm, "AD.EXAMPLE.COM")
	}
	if !strings.Contains(k.ConfigString, "default_realm = AD.EXAMPLE.COM") {
		t.Errorf("krb5 config does not carry the overridden realm:\n%s", k.ConfigString)
	}
}

func TestEmptyDomainRejected(t *testing.T) {
	if _, err := NewKerbruteSession(KerbruteSessionOptions{DomainController: "127.0.0.1"}); err == nil {
		t.Fatal("expected an error for an empty domain")
	}
}
