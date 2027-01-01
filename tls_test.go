package site

import (
	"crypto/tls"
	"net"
	"testing"
	"time"
)

const renewalWindow = 14 * 24 * time.Hour

func renewalOverdue(now, expiry time.Time) bool {
	return !expiry.After(now.Add(renewalWindow))
}

func TestRenewalWindow(t *testing.T) {
	now := time.Unix(0, 0)
	for _, remaining := range []time.Duration{-time.Hour, 0, 14 * 24 * time.Hour} {
		if !renewalOverdue(now, now.Add(remaining)) {
			t.Errorf("expected an alert with %v remaining", remaining)
		}
	}
	if renewalOverdue(now, now.Add(14*24*time.Hour+time.Second)) {
		t.Error("unexpected alert outside the renewal window")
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
			t.Logf("%s issued by %s, expires %s", host, cert.Issuer.CommonName, cert.NotAfter.UTC())
			if renewalOverdue(time.Now(), cert.NotAfter) {
				t.Fatal("certificate expires within 14 days. Check DNS and certificate status in Settings > Pages")
			}
		})
	}
}
