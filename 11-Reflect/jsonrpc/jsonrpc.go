//go:build !solution

package jsonrpc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path"
	"reflect"
	"strings"
)

type methodInfo struct {
	fn      reflect.Value
	reqType reflect.Type
}

func MakeHandler(service interface{}) http.Handler {
	svc := reflect.ValueOf(service)
	if !svc.IsValid() {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		})
	}

	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	errType := reflect.TypeOf((*error)(nil)).Elem()

	methods := map[string]methodInfo{}

	st := svc.Type()
	for i := 0; i < st.NumMethod(); i++ {
		m := st.Method(i)

		mt := m.Type
		if mt.NumIn() != 3 || mt.NumOut() != 2 {
			continue
		}

		if !mt.In(1).Implements(ctxType) {
			continue
		}

		reqT := mt.In(2)
		if reqT.Kind() != reflect.Ptr {
			continue
		}

		if mt.Out(0).Kind() != reflect.Ptr {
			continue
		}

		if !mt.Out(1).Implements(errType) {
			continue
		}

		methods[m.Name] = methodInfo{
			fn:      svc.Method(i),
			reqType: reqT,
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := path.Base(strings.TrimRight(r.URL.Path, "/"))

		mi, ok := methods[name]
		if !ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode("method not found")

			return
		}

		if r.Method != http.MethodPost {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode("method not allowed")

			return
		}

		defer func() {
			if rec := recover(); rec != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode("internal error")
			}
		}()

		req := reflect.New(mi.reqType.Elem())

		dec := json.NewDecoder(r.Body)
		if err := dec.Decode(req.Interface()); err != nil && err != io.EOF {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(err.Error())

			return
		}

		out := mi.fn.Call([]reflect.Value{reflect.ValueOf(r.Context()), req})
		if !out[1].IsNil() {
			e := out[1].Interface().(error)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(e.Error())

			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(out[0].Interface())
	})
}

func Call(ctx context.Context, endpoint string, method string, req, rsp interface{}) error {
	url := endpoint
	if strings.HasSuffix(url, "/") {
		url += method
	} else {
		url += "/" + method
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(req); err != nil {
		return err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &buf)
	if err != nil {
		return err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return readErr
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var msg string
		if err := json.Unmarshal(body, &msg); err != nil {
			msg = strings.TrimSpace(string(body))
		}

		if msg == "" {
			msg = resp.Status
		}

		return errors.New(msg)
	}

	if rsp == nil {
		return nil
	}

	if len(bytes.TrimSpace(body)) == 0 {
		return nil
	}

	return json.Unmarshal(body, rsp)
}
