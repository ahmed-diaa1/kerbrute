package session

import (
	"errors"
	"strings"
	"testing"
)

const revokedErr = "KDC_Error: AS Exchange Error: kerberos error response from KDC: KRB Error: (18) KDC_ERR_CLIENT_REVOKED Client's credentials have been revoked"

func TestRevokedAccountIsNotCalledLockedOut(t *testing.T) {
	k := KerbruteSession{}
	cont, msg := k.HandleKerbError(errors.New(revokedErr))
	if !cont {
		t.Error("a revoked account should not abort the run outside safe mode")
	}
	if !strings.Contains(msg, "disabled") || !strings.Contains(msg, "expired") {
		t.Errorf("message %q should name disabled and expired accounts", msg)
	}
	if strings.Contains(msg, "LOCKED OUT") {
		t.Errorf("message %q still reports a lockout as the only cause", msg)
	}
}

func TestRevokedAccountAbortsInSafeMode(t *testing.T) {
	k := KerbruteSession{SafeMode: true}
	cont, msg := k.HandleKerbError(errors.New(revokedErr))
	if cont {
		t.Error("safe mode should abort")
	}
	if !strings.Contains(msg, "safe mode") {
		t.Errorf("message %q should explain the abort", msg)
	}
}

func TestClockSkewIsRecognised(t *testing.T) {
	k := KerbruteSession{}
	skew := errors.New("KDC_Error: AS Exchange Error: kerberos error response from KDC: KRB Error: (37) KRB_AP_ERR_SKEW Clock skew too great")
	cont, msg := k.HandleKerbError(skew)
	if !cont {
		t.Error("clock skew should not abort the whole run")
	}
	if msg != ClockSkewMessage {
		t.Errorf("message = %q, want %q", msg, ClockSkewMessage)
	}
	if !IsClockSkew(msg) {
		t.Error("IsClockSkew should match the clock skew message")
	}
	if IsClockSkew("Invalid password") {
		t.Error("IsClockSkew matched an unrelated message")
	}
}

func TestClockSkewOnLoginCountsAsValidCredential(t *testing.T) {
	k := KerbruteSession{}
	ok, err := k.TestLoginError(errors.New("KDC_Error: KRB Error: (37) KRB_AP_ERR_SKEW Clock skew too great"))
	if !ok || err == nil {
		t.Fatal("a skew error after successful pre-auth should count as a valid credential")
	}
}
