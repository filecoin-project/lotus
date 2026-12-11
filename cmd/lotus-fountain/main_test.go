package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRemoteIP(t *testing.T) {
	for _, tc := range []struct {
		name       string
		remoteAddr string
		realIP     string
		want       string
	}{
		{
			name:       "public peer",
			remoteAddr: "203.0.113.5:40000",
			want:       "203.0.113.5",
		},
		{
			name:       "public peer claiming another address",
			remoteAddr: "203.0.113.5:40000",
			realIP:     "198.51.100.7",
			want:       "203.0.113.5",
		},
		{
			name:       "loopback proxy",
			remoteAddr: "127.0.0.1:40000",
			realIP:     "198.51.100.7",
			want:       "198.51.100.7",
		},
		{
			name:       "private network proxy",
			remoteAddr: "10.0.0.2:40000",
			realIP:     "198.51.100.7",
			want:       "198.51.100.7",
		},
		{
			name:       "proxy forwarding a value that is not an address",
			remoteAddr: "127.0.0.1:40000",
			realIP:     "198.51.100.7, 203.0.113.5",
			want:       "127.0.0.1",
		},
		{
			name:       "ipv4-mapped form of an address already limited",
			remoteAddr: "127.0.0.1:40000",
			realIP:     "::ffff:198.51.100.7",
			want:       "198.51.100.7",
		},
		{
			name:       "remote address without a port",
			remoteAddr: "203.0.113.5",
			realIP:     "198.51.100.7",
			want:       "203.0.113.5",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/send", nil)
			r.RemoteAddr = tc.remoteAddr
			if tc.realIP != "" {
				r.Header.Set("X-Real-IP", tc.realIP)
			}

			assert.Equal(t, tc.want, remoteIP(r))
		})
	}
}
