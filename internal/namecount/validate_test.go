package namecount

import "testing"

func TestCheckNameTable(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool
	}{
		{name: "Анна"},
		{name: "Ёлка"},
		{name: "Анна-Мария"},
		{name: "", wantErr: true},
		{name: "-", wantErr: true},
		{name: "-Анна", wantErr: true},
		{name: "Анна-", wantErr: true},
		{name: "Анна Мария", wantErr: true},
		{name: "Анна1", wantErr: true},
		{name: "Anna", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckName(tt.name)
			if tt.wantErr && err == nil {
				t.Fatal("expected error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
