package client

import (
	"crypto/tls"
	"net"
	"net/http"
	"time"
)

type Config struct {
	Url     string
	Timeout time.Duration
	Secret  string
}

type Client struct {
	url    string
	secret string

	*http.Client
}

func NewClient(cfg Config) *Client {
	dialer := &net.Dialer{
		Timeout: cfg.Timeout,
	}

	httpClient := &http.Client{
		Timeout: cfg.Timeout,
		Transport: &http.Transport{
			DisableKeepAlives: true,
			DialContext:       dialer.DialContext,
			// DialTLSContext:    dialer.DialContext,
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
				MaxVersion:         tls.VersionTLS12,
			},
		},
	}

	return &Client{
		cfg.Url,
		cfg.Secret,
		httpClient,
	}
}

func (c *Client) GetSecret() string {
	return c.secret
}
