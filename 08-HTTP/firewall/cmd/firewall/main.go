//go:build !solution

package main

import (
	"bytes"
	"flag"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"regexp"
	"strconv"

	"gopkg.in/yaml.v3"
)

type Rule struct {
	Endpoint string `yaml:"endpoint"`

	ForbiddenUserAgents    []string `yaml:"forbidden_user_agents"`
	ForbiddenHeaders       []string `yaml:"forbidden_headers"`
	RequiredHeaders        []string `yaml:"required_headers"`
	MaxRequestLengthBytes  int64    `yaml:"max_request_length_bytes"`
	ForbiddenRequestRe     []string `yaml:"forbidden_request_re"`
	MaxResponseLengthBytes int64    `yaml:"max_response_length_bytes"`
	ForbiddenResponseCodes []int    `yaml:"forbidden_response_codes"`
	ForbiddenResponseRe    []string `yaml:"forbidden_response_re"`

	forbiddenUserAgentsRe []*regexp.Regexp `yaml:"-"`
	forbiddenHeadersRe    []*regexp.Regexp `yaml:"-"`
	forbiddenRequestReRe  []*regexp.Regexp `yaml:"-"`
	forbiddenResponseReRe []*regexp.Regexp `yaml:"-"`
}

type Config struct {
	Rules []Rule `yaml:"rules"`
}

type firewallTransport struct {
	base  http.RoundTripper
	rules []Rule
}

func main() {
	serviceAddr := flag.String("service-addr", "", "address of protected service")
	listenAddr := flag.String("addr", "", "address to listen on")
	confPath := flag.String("conf", "", "path to config yaml")
	flag.Parse()

	if *serviceAddr == "" || *listenAddr == "" || *confPath == "" {
		log.Fatal("service-addr, addr and conf must be set")
	}

	f, err := os.Open(*confPath)
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		_ = f.Close()
	}()

	var cfg Config

	dec := yaml.NewDecoder(f)
	if err = dec.Decode(&cfg); err != nil && err != io.EOF {
		log.Fatal(err)
	}

	for i := range cfg.Rules {
		compileRule(&cfg.Rules[i])
	}

	target, err := url.Parse(*serviceAddr)
	if err != nil {
		log.Fatal(err)
	}

	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Transport = &firewallTransport{
		base:  http.DefaultTransport,
		rules: cfg.Rules,
	}

	log.Printf("listening on %s, proxying to %s", *listenAddr, *serviceAddr)

	if err := http.ListenAndServe(*listenAddr, proxy); err != nil {
		log.Fatal(err)
	}
}

func compileRule(r *Rule) {
	for _, p := range r.ForbiddenUserAgents {
		r.forbiddenUserAgentsRe = append(r.forbiddenUserAgentsRe, regexp.MustCompile(p))
	}

	for _, p := range r.ForbiddenHeaders {
		r.forbiddenHeadersRe = append(r.forbiddenHeadersRe, regexp.MustCompile(p))
	}

	for _, p := range r.ForbiddenRequestRe {
		r.forbiddenRequestReRe = append(r.forbiddenRequestReRe, regexp.MustCompile(p))
	}

	for _, p := range r.ForbiddenResponseRe {
		r.forbiddenResponseReRe = append(r.forbiddenResponseReRe, regexp.MustCompile(p))
	}
}

func (t *firewallTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	rules := t.matchingRules(req.URL.Path)

	var reqBody []byte

	if len(rules) > 0 && needRequestBody(rules, req) {
		data, err := io.ReadAll(req.Body)
		if err != nil {
			if req.Body != nil {
				_ = req.Body.Close()
			}

			return forbiddenResponse(req), nil
		}

		reqBody = data

		if req.Body != nil {
			_ = req.Body.Close()
		}

		req.Body = io.NopCloser(bytes.NewReader(reqBody))
		req.ContentLength = int64(len(reqBody))

		if len(reqBody) > 0 {
			req.Header.Set("Content-Length", strconv.Itoa(len(reqBody)))
		} else {
			req.Header.Del("Content-Length")
		}
	}

	if len(rules) > 0 && isRequestBlocked(rules, req, reqBody) {
		if req.Body != nil {
			_ = req.Body.Close()
		}

		return forbiddenResponse(req), nil
	}

	resp, err := t.base.RoundTrip(req)
	if err != nil {
		return resp, err
	}

	if len(rules) == 0 {
		return resp, nil
	}

	if isResponseHeaderBlocked(rules, resp) {
		_ = resp.Body.Close()

		return forbiddenResponse(req), nil
	}

	needBody := needResponseBody(rules, resp)
	if !needBody {
		return resp, nil
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		_ = resp.Body.Close()

		return forbiddenResponse(req), nil
	}

	_ = resp.Body.Close()

	if isResponseBodyBlocked(rules, respBody) {
		return forbiddenResponse(req), nil
	}

	resp.Body = io.NopCloser(bytes.NewReader(respBody))
	resp.ContentLength = int64(len(respBody))

	if len(respBody) > 0 {
		resp.Header.Set("Content-Length", strconv.Itoa(len(respBody)))
	} else {
		resp.Header.Del("Content-Length")
	}

	return resp, nil
}

func (t *firewallTransport) matchingRules(path string) []*Rule {
	var res []*Rule

	for i := range t.rules {
		r := &t.rules[i]

		if r.Endpoint == "" || r.Endpoint == path {
			res = append(res, r)
		}
	}

	return res
}

func needRequestBody(rules []*Rule, req *http.Request) bool {
	for _, r := range rules {
		if len(r.forbiddenRequestReRe) > 0 {
			return true
		}

		if r.MaxRequestLengthBytes > 0 && req.ContentLength <= 0 {
			return true
		}
	}

	return false
}

func isRequestBlocked(rules []*Rule, req *http.Request, body []byte) bool {
	ua := req.Header.Get("User-Agent")
	headers := headerSnapshot(req.Header)

	for _, r := range rules {
		for _, re := range r.forbiddenUserAgentsRe {
			if re.MatchString(ua) {
				return true
			}
		}

		for _, re := range r.forbiddenHeadersRe {
			if re.MatchString(headers) {
				return true
			}
		}

		for _, name := range r.RequiredHeaders {
			if req.Header.Get(name) == "" {
				return true
			}
		}

		if r.MaxRequestLengthBytes > 0 {
			if req.ContentLength > 0 && req.ContentLength > r.MaxRequestLengthBytes {
				return true
			}

			if req.ContentLength <= 0 && body != nil && int64(len(body)) > r.MaxRequestLengthBytes {
				return true
			}
		}

		if len(r.forbiddenRequestReRe) > 0 && body != nil {
			for _, re := range r.forbiddenRequestReRe {
				if re.Match(body) {
					return true
				}
			}
		}
	}

	return false
}

func isResponseHeaderBlocked(rules []*Rule, resp *http.Response) bool {
	for _, r := range rules {
		if r.MaxResponseLengthBytes > 0 && resp.ContentLength > 0 &&
			resp.ContentLength > r.MaxResponseLengthBytes {
			return true
		}

		for _, code := range r.ForbiddenResponseCodes {
			if resp.StatusCode == code {
				return true
			}
		}
	}

	return false
}

func needResponseBody(rules []*Rule, resp *http.Response) bool {
	for _, r := range rules {
		if len(r.forbiddenResponseReRe) > 0 {
			return true
		}

		if r.MaxResponseLengthBytes > 0 && resp.ContentLength <= 0 {
			return true
		}
	}

	return false
}

func isResponseBodyBlocked(rules []*Rule, body []byte) bool {
	for _, r := range rules {
		if r.MaxResponseLengthBytes > 0 && int64(len(body)) > r.MaxResponseLengthBytes {
			return true
		}

		for _, re := range r.forbiddenResponseReRe {
			if re.Match(body) {
				return true
			}
		}
	}

	return false
}

func headerSnapshot(h http.Header) string {
	var buf bytes.Buffer

	for k, vs := range h {
		for _, v := range vs {
			buf.WriteString(k)
			buf.WriteString(": ")
			buf.WriteString(v)
			buf.WriteString("\n")
		}
	}

	return buf.String()
}

func forbiddenResponse(req *http.Request) *http.Response {
	body := []byte("Forbidden")

	hdr := make(http.Header)
	hdr.Set("Content-Type", "text/plain; charset=utf-8")
	hdr.Set("Content-Length", strconv.Itoa(len(body)))

	return &http.Response{
		Status:        "403 Forbidden",
		StatusCode:    http.StatusForbidden,
		Proto:         "HTTP/1.1",
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        hdr,
		Body:          io.NopCloser(bytes.NewReader(body)),
		ContentLength: int64(len(body)),
		Request:       req,
	}
}
