package handlers

import (
	"net/http/httptest"
	"testing"
)

func TestWebsocketTokenFromAuthorizationHeader(t *testing.T) {
	request := httptest.NewRequest("GET", "/ws", nil)
	request.Header.Set("Authorization", "Bearer header-token")

	token, err := websocketToken(request)
	if err != nil {
		t.Fatalf("websocketToken() error = %v", err)
	}
	if token != "header-token" {
		t.Fatalf("websocketToken() = %q, want %q", token, "header-token")
	}
}

func TestWebsocketTokenFromSubprotocol(t *testing.T) {
	request := httptest.NewRequest("GET", "/ws", nil)
	request.Header.Set("Sec-WebSocket-Protocol", "access_token, protocol-token")

	token, err := websocketToken(request)
	if err != nil {
		t.Fatalf("websocketToken() error = %v", err)
	}
	if token != "protocol-token" {
		t.Fatalf("websocketToken() = %q, want %q", token, "protocol-token")
	}
}

func TestCheckOrigin(t *testing.T) {
	handler := NewWSHandler(nil, nil, nil, nil, 0, 0, []string{"https://chat.example.com"})

	tests := []struct {
		name   string
		host   string
		origin string
		want   bool
	}{
		{name: "configured origin", host: "api.example.com", origin: "https://chat.example.com", want: true},
		{name: "same host", host: "api.example.com", origin: "https://api.example.com", want: true},
		{name: "untrusted origin", host: "api.example.com", origin: "https://evil.example.com", want: false},
		{name: "non-browser client", host: "api.example.com", origin: "", want: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest("GET", "https://"+test.host+"/ws", nil)
			request.Host = test.host
			if test.origin != "" {
				request.Header.Set("Origin", test.origin)
			}
			if got := handler.checkOrigin(request); got != test.want {
				t.Fatalf("checkOrigin() = %v, want %v", got, test.want)
			}
		})
	}
}
