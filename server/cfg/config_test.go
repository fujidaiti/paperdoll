package cfg

import "testing"

func TestRead(t *testing.T) {
	tests := []struct {
		name      string
		port      string
		httpProxy string
		wantErr   bool
		wantProxy string
	}{
		{name: "with proxy", port: "8080", httpProxy: "http://127.0.0.1:8081", wantProxy: "http://127.0.0.1:8081"},
		{name: "empty proxy", port: "8080"},
		{name: "invalid proxy", port: "8080", httpProxy: "127.0.0.1:8081", wantErr: true},
		{name: "empty port", wantErr: true},
		{name: "invalid port", port: "65536", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("APP_EMAIL_TRANSPORT", "dbg")
			t.Setenv("APP_EMAIL_FROM", "noreply@paperdoll.test")
			t.Setenv("APP_SMTP_HOST", "127.0.0.1")
			t.Setenv("APP_SMTP_PORT", "1025")
			t.Setenv("APP_PORT", tt.port)
			t.Setenv("APP_HTTP_PROXY", tt.httpProxy)

			got, err := Read()
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Port != 8080 {
				t.Errorf("Port = %d, want 8080", got.Port)
			}
			switch {
			case tt.wantProxy == "" && got.HTTPProxy != nil:
				t.Errorf("HTTPProxy = %q, want nil", got.HTTPProxy)
			case tt.wantProxy != "" && (got.HTTPProxy == nil || got.HTTPProxy.String() != tt.wantProxy):
				t.Errorf("HTTPProxy = %v, want %q", got.HTTPProxy, tt.wantProxy)
			}
		})
	}
}
