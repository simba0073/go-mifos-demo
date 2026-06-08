package fineract

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	db "go-mifos-demo/internal/databases"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type Client struct {
	BaseURL string
	Tenant  string
	User    string
	Pass    string
	Http    *http.Client
}

func NewFineractClient() *Client {

	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
	}

	return &Client{
		BaseURL: os.Getenv("FINERACT_BASE_URL"),
		Tenant:  os.Getenv("FINERACT_TENANT"),
		User:    os.Getenv("FINERACT_USERNAME"),
		Pass:    os.Getenv("FINERACT_PASSWORD"),
		Http: &http.Client{
			Transport: transport,
		},
	}
}

func (c *Client) auth() string {
	return base64.StdEncoding.EncodeToString([]byte(c.User + ":" + c.Pass))
}

func (c *Client) authHeader() string {
	auth := c.User + ":" + c.Pass
	return base64.StdEncoding.EncodeToString([]byte(auth))
}

func (c *Client) Get(path string) ([]byte, error) {

	url := c.BaseURL + path

	req, _ := http.NewRequest(http.MethodGet, url, nil)

	req.Header.Set("Authorization", "Basic "+c.auth())
	req.Header.Set("Fineract-Platform-TenantId", c.Tenant)

	start := time.Now()
	resp, err := c.Http.Do(req)
	duration := time.Since(start)
	if err != nil {

		c.log("GET", path, "", err.Error(), 500, duration.Milliseconds())
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	c.log("GET", path, "", string(body), resp.StatusCode, duration.Milliseconds())

	return body, nil
}

func (c *Client) Post(path string, payload any) ([]byte, error) {

	bodyReq, _ := json.Marshal(payload)
	log.Println("Request Payload:", string(bodyReq))
	log.Println("Request URL:", payload) // Debug
	url := c.BaseURL + path

	req, _ := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(bodyReq))

	req.Header.Set("Authorization", "Basic "+c.auth())
	req.Header.Set("Fineract-Platform-TenantId", c.Tenant)
	req.Header.Set("Content-Type", "application/json")

	start := time.Now()
	resp, err := c.Http.Do(req)
	duration := time.Since(start)
	if err != nil {

		c.log("POST", path, string(bodyReq), err.Error(), 500, duration.Milliseconds())
		return nil, err
	}
	defer resp.Body.Close()

	bodyRes, _ := io.ReadAll(resp.Body)

	c.log("POST", path, string(bodyReq), string(bodyRes), resp.StatusCode, duration.Milliseconds())

	return bodyRes, nil
}

func (c *Client) log(method, endpoint, reqBody, respBody string, status int, latency int64) {
	conn := db.Connect() //
	_, _ = conn.Exec(
		`INSERT INTO schema_switch
		(method, endpoint, request_body, response_body, status_code, latency_ms)
		VALUES (?, ?, ?, ?, ?, ?)`,
		method,
		endpoint,
		reqBody,
		respBody,
		status,
		latency,
	)
}
