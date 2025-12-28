package util

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestShouldCreateGeneSySFolder(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(base string) string
		wantBool bool
		wantErr  error
	}{
		{
			name: "BasePathDoesNotExist",
			setup: func(base string) string {
				return filepath.Join(base, "does_not_exist")
			},
			wantBool: true,
			wantErr:  nil,
		},
		{
			name: "BaseExistsButGenesysMissing",
			setup: func(base string) string {
				return base
			},
			wantBool: true,
			wantErr:  nil,
		},
		{
			name: "GenesysIsFileNotDir",
			setup: func(base string) string {
				p := filepath.Join(base, ".genesys")
				if err := os.WriteFile(p, []byte("not a dir"), 0644); err != nil {
					t.Fatalf("setup error: %v", err)
				}
				return base
			},
			wantBool: false,
			wantErr:  ErrNotDir,
		},
		{
			name: "ValidGenesysFolder",
			setup: func(base string) string {
				p := filepath.Join(base, ".genesys")
				if err := os.Mkdir(p, 0755); err != nil {
					t.Fatalf("setup error: %v", err)
				}
				return base
			},
			wantBool: false,
			wantErr:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := t.TempDir()
			path := tt.setup(base)

			gotBool, gotErr := ShouldCreateGeneSySFolder(path)

			if gotBool != tt.wantBool {
				t.Errorf("expected bool %v, got %v", tt.wantBool, gotBool)
			}

			if !errors.Is(gotErr, tt.wantErr) {
				t.Errorf("expected error %v, got %v", tt.wantErr, gotErr)
			}
		})
	}
}
