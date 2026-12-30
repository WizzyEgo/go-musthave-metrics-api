package buildinfo

import (
	"bytes"
	"os"
	"testing"
)

func TestPrint(t *testing.T) {
	tests := []struct {
		name                  string
		version, date, commit string
		want                  string
	}{
		{
			name:    "all values set",
			version: "v1.2.3",
			date:    "2026-12-30",
			commit:  "abc1234",
			want:    "Build version: v1.2.3\nBuild date: 2026-12-30\nBuild commit: abc1234\n",
		},
		{
			name: "no values set",
			want: "Build version: N/A\nBuild date: N/A\nBuild commit: N/A\n",
		},
		{
			name:    "only version set",
			version: "v1.2.3",
			want:    "Build version: v1.2.3\nBuild date: N/A\nBuild commit: N/A\n",
		},
		{
			name: "only date set",
			date: "2026-12-30",
			want: "Build version: N/A\nBuild date: 2026-12-30\nBuild commit: N/A\n",
		},
		{
			name:   "only commit set",
			commit: "abc1234",
			want:   "Build version: N/A\nBuild date: N/A\nBuild commit: abc1234\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			Print(&buf, tt.version, tt.date, tt.commit)
			if got := buf.String(); got != tt.want {
				t.Errorf("Print() = %q, want %q", got, tt.want)
			}
		})
	}
}

func ExamplePrint() {
	Print(os.Stdout, "v1.2.3", "", "abc1234")
	// Output:
	// Build version: v1.2.3
	// Build date: N/A
	// Build commit: abc1234
}
