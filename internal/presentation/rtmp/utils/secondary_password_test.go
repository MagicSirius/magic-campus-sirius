package utils

import (
	"testing"

	pkgerrors "mcgame-server/pkg/errors"
)

type verificationStub bool

func (v verificationStub) IsSecondaryPasswordVerified() bool { return bool(v) }

func TestRequireSecondaryPasswordVerified(t *testing.T) {
	tests := []struct {
		name string
		conn verificationStub
		wantErr bool
	}{
		{name: "locked connection is rejected", conn: false, wantErr: true},
		{name: "verified connection is accepted", conn: true, wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := RequireSecondaryPasswordVerified(tt.conn)
			if tt.wantErr && err != pkgerrors.ErrUnauthorized {
				t.Fatalf("expected ErrUnauthorized, got %v", err)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected nil, got %v", err)
			}
		})
	}
}

func TestRequireSecondaryPasswordVerifiedRejectsNil(t *testing.T) {
	if err := RequireSecondaryPasswordVerified(nil); err != pkgerrors.ErrUnauthorized {
		t.Fatalf("expected ErrUnauthorized for nil connection, got %v", err)
	}
}
