package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNativeLaunchRequiresExplicitWindowsNetworking(t *testing.T) {
	s := new(Server)
	for _, body := range []string{
		`{"action":"native","target":"C:\\Apps\\Demo.exe","box":"Karnize"}`,
		`{"action":"native","target":"C:\\Apps\\Demo.exe","box":"Karnize","use_windows_network":false}`,
	} {
		request := httptest.NewRequest(http.MethodPost, "/api/region", strings.NewReader(body))
		response := httptest.NewRecorder()
		s.regionAction(context.Background(), response, request)
		if response.Code != http.StatusPreconditionFailed || !strings.Contains(response.Body.String(), "Protected EXE launch is unavailable") {
			t.Fatalf("launch without network consent returned %d: %s", response.Code, response.Body)
		}
	}
}
