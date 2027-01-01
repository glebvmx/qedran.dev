package site

import (
	"crypto/tls"
	"fmt"
	"net"
	"testing"
	"time"
)

const day = 24 * time.Hour

func expiryStatus(remaining time.Duration) string {
	switch {
	case remaining <= 14*day:
		return "error"
	case remaining <= 30*day:
		return "warning"
	default:
		return "ok"
	}
}

func TestExpiryStatus(t *testing.T) {
	for remaining, want := range map[time.Duration]string{
		-day:                 "error",
		14 * day:             "error",
		14*day + time.Second: "warning",
		30 * day:             "warning",
		30*day + time.Second: "ok",
	} {
		if got := expiryStatus(remaining); got != want {
			t.Errorf("%v remaining: got %s, want %s", remaining, got, want)
		}
	}
}

func TestPagesTLS(t *testing.T) {
	for _, host := range []string{"qedran.dev", "www.qedran.dev"} {
		t.Run(host, func(t *testing.T) {
			dialer := &net.Dialer{Timeout: 15 * time.Second}
			conn, err := tls.DialWithDialer(dialer, "tcp", host+":443", &tls.Config{ServerName: host})
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			cert := conn.ConnectionState().PeerCertificates[0]
			expiry := cert.NotAfter.UTC()
			t.Logf("%s issued by %s, expires %s", host, cert.Issuer.CommonName, expiry)
			switch expiryStatus(time.Until(expiry)) {
			case "warning":
				fmt.Printf("::warning::%s certificate expires %s. Check Pages renewal status.\n", host, expiry)
			case "error":
				t.Fatal("certificate expires within 14 days. Check DNS and certificate status in Settings > Pages")
			}
		})
	}
}
