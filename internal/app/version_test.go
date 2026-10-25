package app

import "testing"

func TestCheckBuildVersion(t *testing.T) {
	tests := []struct {
		name    string
		binary  string
		spa     string
		wantErr string
	}{
		{name: "same version", binary: "a61ea07-dirty", spa: "a61ea07-dirty"},
		{name: "same tag", binary: "v1.0.0", spa: "v1.0.0"},
		{
			name:    "stale dist",
			binary:  "a61ea07-dirty",
			spa:     "de0a2b9-dirty",
			wantErr: `embedded SPA version "de0a2b9-dirty" does not match binary version "a61ea07-dirty": run go tool task build`,
		},
		{
			name:    "no stamp",
			binary:  "a61ea07",
			spa:     "",
			wantErr: "the embedded SPA has no build stamp: run go tool task build",
		},
		{
			name:    "no stamp and no binary version",
			binary:  "",
			spa:     "",
			wantErr: "the embedded SPA has no build stamp: run go tool task build",
		},
		{
			name:    "default binary version",
			binary:  "dev",
			spa:     "a61ea07",
			wantErr: `embedded SPA version "a61ea07" does not match binary version "dev": run go tool task build`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckBuildVersion(tt.binary, tt.spa)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("CheckBuildVersion(%q, %q) = %v, want nil", tt.binary, tt.spa, err)
				}

				return
			}

			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("CheckBuildVersion(%q, %q) = %v, want %q", tt.binary, tt.spa, err, tt.wantErr)
			}
		})
	}
}
