package services

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

const testCalendar = "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nEND:VCALENDAR\r\n"

func TestCalendarFetch(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/valid", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Referer") != "" {
			t.Error("the calendar URL leaked through the Referer header")
		}
		w.Write([]byte(testCalendar))
	})
	mux.Handle("/redirect", http.RedirectHandler("/valid", http.StatusFound))
	mux.Handle("/loop", http.RedirectHandler("/loop", http.StatusFound))
	mux.Handle("/file", http.RedirectHandler("file:///etc/passwd", http.StatusFound))
	mux.Handle("/missing", http.NotFoundHandler())
	mux.HandleFunc("/html", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("<html></html>")) })
	mux.HandleFunc("/failure", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) })
	mux.HandleFunc("/large", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(testCalendar + strings.Repeat(" ", calendarMaxSize)))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	service := newCalendarService(http.DefaultTransport)
	tests := []struct {
		name string
		url  string
		err  error
	}{
		{"valid", server.URL + "/valid", nil},
		{"redirect", server.URL + "/redirect", nil},
		{"redirect loop", server.URL + "/loop", ErrCalendarUnreachable},
		{"redirect to a local file", server.URL + "/file", ErrCalendarInvalidURL},
		{"missing", server.URL + "/missing", ErrCalendarExpired},
		{"web page", server.URL + "/html", ErrCalendarInvalid},
		{"server failure", server.URL + "/failure", ErrCalendarUnreachable},
		{"too large", server.URL + "/large", ErrCalendarTooLarge},
		{"unsupported scheme", "ftp://example.com/edt.ics", ErrCalendarInvalidURL},
		{"relative", "/edt.ics", ErrCalendarInvalidURL},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			content, err := service.Fetch(context.Background(), tc.url)
			if !errors.Is(err, tc.err) {
				t.Fatalf("expected error %v, got %v", tc.err, err)
			}
			if tc.err == nil && content != testCalendar {
				t.Fatalf("unexpected content %q", content)
			}
		})
	}
}

func TestCalendarFetchRejectsInternalServers(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("the internal server was reached")
	}))
	defer server.Close()

	if _, err := NewCalendarService().Fetch(context.Background(), server.URL); !errors.Is(err, ErrCalendarInvalidURL) {
		t.Fatalf("expected %v, got %v", ErrCalendarInvalidURL, err)
	}
}

func TestIsPublicAddress(t *testing.T) {
	tests := map[string]bool{
		"8.8.8.8":              true,
		"2001:4860:4860::8888": true,
		"127.0.0.1":            false,
		"10.0.0.1":             false,
		"172.17.0.1":           false,
		"192.168.1.1":          false,
		"169.254.169.254":      false,
		"100.64.0.1":           false,
		"0.0.0.0":              false,
		"::1":                  false,
		"::ffff:127.0.0.1":     false,
		"fd00::1":              false,
		"fe80::1":              false,
		"64:ff9b::7f00:1":      false,
	}
	for address, expected := range tests {
		if isPublicAddress(netip.MustParseAddr(address)) != expected {
			t.Errorf("unexpected result for %s", address)
		}
	}
}
