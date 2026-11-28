package adminhttp

import (
    "net/http"
    "net/http/httptest"
    "testing"

    "go.uber.org/zap"

    "mcgame-server/internal/infrastructure/config"
)

func TestWithAdminAuth(t *testing.T) {
    tests := []struct {
        name       string
        secret     string
        bearer     string
        header     string
        wantStatus int
    }{
        {name: "missing configured secret fails closed", wantStatus: http.StatusServiceUnavailable},
        {name: "missing request secret", secret: "strong-secret", wantStatus: http.StatusUnauthorized},
        {name: "wrong request secret", secret: "strong-secret", header: "wrong", wantStatus: http.StatusUnauthorized},
        {name: "valid X-Admin-Secret", secret: "strong-secret", header: "strong-secret", wantStatus: http.StatusNoContent},
        {name: "valid bearer token", secret: "strong-secret", bearer: "Bearer strong-secret", wantStatus: http.StatusNoContent},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            server := &Server{
                config: config.AdminHTTPConfig{Secret: tt.secret},
                logger: zap.NewNop(),
            }
            handler := server.withAdminAuth(func(w http.ResponseWriter, _ *http.Request) {
                w.WriteHeader(http.StatusNoContent)
            })

            request := httptest.NewRequest(http.MethodPost, "/api/admin/test", nil)
            if tt.header != "" {
                request.Header.Set("X-Admin-Secret", tt.header)
            }
            if tt.bearer != "" {
                request.Header.Set("Authorization", tt.bearer)
            }
            response := httptest.NewRecorder()
            handler(response, request)

            if response.Code != tt.wantStatus {
                t.Fatalf("status = %d, want %d; body=%s", response.Code, tt.wantStatus, response.Body.String())
            }
        })
    }
}
