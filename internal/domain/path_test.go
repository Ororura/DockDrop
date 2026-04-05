package domain

import "testing"

func TestCleanRelativePath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "root", input: "", want: ""},
		{name: "normal", input: "docs/readme.txt", want: "docs/readme.txt"},
		{name: "slashes normalized", input: `docs\notes.txt`, want: "docs/notes.txt"},
		{name: "clean current", input: "./docs/../docs/a.txt", want: "docs/a.txt"},
		{name: "reject traversal", input: "../../etc/passwd", wantErr: true},
		{name: "reject control", input: "bad\x00name", wantErr: true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := CleanRelativePath(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %q want %q", got, tt.want)
			}
		})
	}
}
