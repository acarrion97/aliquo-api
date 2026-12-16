package api

import (
	"database/sql"
	"net"
	"testing"
	"time"
)

func TestGuardCredentialResult(t *testing.T) {
	now := time.Date(2026, time.December, 16, 12, 0, 0, 0, time.UTC)
	base := guardCredential{
		ID: 7, Status: "activa", ExpiresAt: now.Add(time.Hour),
		UsesConsumed: 0, UsesLimit: 1, InvitationID: 8, CommunityID: 9,
		InvitationCommunityID: 9,
		InvitationType:        "visita", ValidFrom: now.Add(-time.Hour),
		ValidUntil: now.Add(time.Hour), InvitationState: "vigente",
		VisitorID:   sql.NullInt64{Int64: 10, Valid: true},
		VisitorName: "Ada Lovelace", UnitID: 11, UnitName: "A-11",
	}

	tests := []struct {
		name       string
		change     func(*guardCredential)
		wantValid  bool
		wantStatus string
	}{
		{name: "active pass", wantValid: true, wantStatus: "activa"},
		{
			name: "consumed pass",
			change: func(credential *guardCredential) {
				credential.UsesConsumed = 1
			},
			wantStatus: "consumido",
		},
		{
			name: "expired pass",
			change: func(credential *guardCredential) {
				credential.ExpiresAt = now
			},
			wantStatus: "expirado",
		},
		{
			name: "future invitation",
			change: func(credential *guardCredential) {
				credential.ValidFrom = now.Add(time.Minute)
			},
			wantStatus: "aun_no_vigente",
		},
		{
			name: "credential community mismatch",
			change: func(credential *guardCredential) {
				credential.CommunityID = 12
			},
			wantStatus: "comunidad_no_autorizada",
		},
		{
			name: "cancelled invitation",
			change: func(credential *guardCredential) {
				credential.InvitationState = "cancelada"
			},
			wantStatus: "revocado",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			credential := base
			if test.change != nil {
				test.change(&credential)
			}
			result := credential.result(now)
			if result.Valid != test.wantValid || result.Status != test.wantStatus {
				t.Fatalf("result = valid %t, status %q; want valid %t, status %q",
					result.Valid, result.Status, test.wantValid, test.wantStatus)
			}
			if test.name == "credential community mismatch" {
				protected := guardResultForCommunity(result, 9)
				if protected.VisitorName != "" || protected.UnitName != "" || protected.Valid {
					t.Fatalf("foreign community details were not hidden: %+v", protected)
				}
			}
		})
	}
}

func TestRemoteIP(t *testing.T) {
	for _, input := range []string{"127.0.0.1:8080", "[::1]:8080"} {
		got, err := remoteIP(input)
		if err != nil || net.ParseIP(got) == nil {
			t.Fatalf("remoteIP(%q) = %q, %v", input, got, err)
		}
	}
	if _, err := remoteIP("not-an-ip:port"); err == nil {
		t.Fatal("remoteIP should reject invalid addresses")
	}
}
