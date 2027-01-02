package services

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"syscall"
	"time"
)

const (
	calendarMaxSize      = 5 << 20
	calendarHeaderSize   = 1 << 10
	calendarTimeout      = 20 * time.Second
	calendarMaxRedirects = 5
)

var (
	ErrCalendarInvalidURL  = errors.New("invalid calendar URL")
	ErrCalendarExpired     = errors.New("calendar is no longer available at this URL")
	ErrCalendarTooLarge    = errors.New("calendar is too large")
	ErrCalendarInvalid     = errors.New("URL does not provide an iCalendar file")
	ErrCalendarUnreachable = errors.New("calendar server could not be reached")
)

var calendarBlockedNetworks = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2002::/16"),
}

type CalendarService interface {
	Fetch(ctx context.Context, rawURL string) (string, error)
}

type calendarService struct {
	client *http.Client
}

func NewCalendarService() CalendarService {
	dialer := &net.Dialer{Timeout: 10 * time.Second, Control: rejectInternalAddress}
	return newCalendarService(&http.Transport{
		DialContext:         dialer.DialContext,
		ForceAttemptHTTP2:   true,
		TLSHandshakeTimeout: 10 * time.Second,
		IdleConnTimeout:     30 * time.Second,
		MaxIdleConns:        10,
	})
}

func newCalendarService(transport http.RoundTripper) *calendarService {
	return &calendarService{client: &http.Client{
		Timeout:       calendarTimeout,
		Transport:     transport,
		CheckRedirect: checkCalendarRedirect,
	}}
}

func (s *calendarService) Fetch(ctx context.Context, rawURL string) (string, error) {
	target, err := url.Parse(rawURL)
	if err != nil || !isCalendarURL(target) {
		return "", ErrCalendarInvalidURL
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return "", ErrCalendarInvalidURL
	}
	req.Header.Set("Accept", "text/calendar, */*;q=0.5")
	req.Header.Set("User-Agent", "Alexandrie")

	resp, err := s.client.Do(req)
	if errors.Is(err, ErrCalendarInvalidURL) {
		return "", ErrCalendarInvalidURL
	}
	if err != nil {
		return "", ErrCalendarUnreachable
	}
	defer resp.Body.Close()

	if err := checkCalendarStatus(resp.StatusCode); err != nil {
		return "", err
	}
	return readCalendar(resp.Body)
}

func isCalendarURL(target *url.URL) bool {
	return (target.Scheme == "http" || target.Scheme == "https") && target.Hostname() != ""
}

func checkCalendarRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= calendarMaxRedirects {
		return ErrCalendarUnreachable
	}
	if !isCalendarURL(req.URL) {
		return ErrCalendarInvalidURL
	}
	req.Header.Del("Referer")
	return nil
}

func checkCalendarStatus(status int) error {
	switch status {
	case http.StatusOK:
		return nil
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusGone:
		return ErrCalendarExpired
	default:
		return ErrCalendarUnreachable
	}
}

func readCalendar(body io.Reader) (string, error) {
	content, err := io.ReadAll(io.LimitReader(body, calendarMaxSize+1))
	if err != nil {
		return "", ErrCalendarUnreachable
	}
	if len(content) > calendarMaxSize {
		return "", ErrCalendarTooLarge
	}
	header := content[:min(len(content), calendarHeaderSize)]
	if !bytes.Contains(bytes.ToUpper(header), []byte("BEGIN:VCALENDAR")) {
		return "", ErrCalendarInvalid
	}
	return string(content), nil
}

func rejectInternalAddress(_, address string, _ syscall.RawConn) error {
	addrPort, err := netip.ParseAddrPort(address)
	if err != nil || !isPublicAddress(addrPort.Addr()) {
		return ErrCalendarInvalidURL
	}
	return nil
}

func isPublicAddress(addr netip.Addr) bool {
	addr = addr.Unmap().WithZone("")
	if !addr.IsGlobalUnicast() || addr.IsPrivate() {
		return false
	}
	for _, network := range calendarBlockedNetworks {
		if network.Contains(addr) {
			return false
		}
	}
	return true
}
