package gui

import (
	"fmt"
	"github.com/dop251/goja"
	"github.com/marrow16/gogol/gui/shortcuts"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func registerJavascriptHttp(core *Core, rt *goja.Runtime, ah shortcuts.ActionHolder) {
	jsh := &jsHttp{
		core:            core,
		rt:              rt,
		ah:              ah,
		client:          &http.Client{Timeout: 10 * time.Second},
		maxResponseSize: 10 * 1024 * 1024,
	}
	_ = rt.Set("http", jsh)
	_ = rt.Set("Request", func(call goja.ConstructorCall) *goja.Object {
		if len(call.Arguments) > 0 {
			method := "GET"
			u := ""
			if len(call.Arguments) == 1 {
				u = call.Arguments[0].ToString().String()
			} else {
				method = call.Arguments[0].ToString().String()
				u = call.Arguments[1].ToString().String()
			}
			var body io.Reader
			cl := 0
			if len(call.Arguments) > 2 {
				bs := call.Arguments[2].ToString().String()
				body = strings.NewReader(bs)
				cl = len(bs)
			}
			if req, err := http.NewRequest(method, u, body); err == nil {
				req.ContentLength = int64(cl)
				return rt.ToValue(&jsHttpRequest{
					jsh: jsh,
					req: req,
				}).ToObject(rt)
			} else {
				jsh.logError(err, "Request()")
			}
		}
		return nil
	})
}

type jsHttp struct {
	core            *Core
	rt              *goja.Runtime
	ah              shortcuts.ActionHolder
	client          *http.Client
	maxResponseSize int64
}

func (j *jsHttp) Timeout(args ...any) int64 {
	if len(args) > 0 {
		switch arg := args[0].(type) {
		case int:
			j.client.Timeout = time.Duration(arg) * time.Millisecond
		case int64:
			j.client.Timeout = time.Duration(arg) * time.Millisecond
		case float64:
			j.client.Timeout = time.Duration(arg) * time.Millisecond
		}
	}
	return j.client.Timeout.Milliseconds()
}

func (j *jsHttp) MaxResponseSize(args ...any) int64 {
	if len(args) > 0 {
		switch arg := args[0].(type) {
		case int:
			if arg > 0 {
				j.maxResponseSize = int64(arg)
			}
		case int64:
			if arg > 0 {
				j.maxResponseSize = arg
			}
		case float64:
			if arg > 0 {
				j.maxResponseSize = int64(arg)
			}
		}
	}
	return j.maxResponseSize
}

func (j *jsHttp) Get(url string) *jsHttpResponse {
	const name = "http.Get()"
	if res, err := j.client.Get(url); err == nil {
		return newJsHttpResponse(j, name, res)
	} else {
		j.logError(err, name)
		return nil
	}
}

func (j *jsHttp) Head(url string) *jsHttpResponse {
	const name = "http.Head()"
	if res, err := j.client.Head(url); err == nil {
		return newJsHttpResponse(j, name, res)
	} else {
		j.logError(err, name)
		return nil
	}
}

func (j *jsHttp) Post(url string, contentType string, body string) *jsHttpResponse {
	const name = "http.Post()"
	var bodyReader io.Reader
	if len(body) > 0 {
		bodyReader = strings.NewReader(body)
	}
	if res, err := j.client.Post(url, contentType, bodyReader); err == nil {
		return newJsHttpResponse(j, name, res)
	} else {
		j.logError(err, name)
		return nil
	}
}

func (j *jsHttp) Put(url string, contentType string, body string) *jsHttpResponse {
	const name = "http.Put()"
	var bodyReader io.Reader
	if len(body) > 0 {
		bodyReader = strings.NewReader(body)
	}
	if req, err := http.NewRequest(http.MethodPut, url, bodyReader); err == nil {
		req.Header.Set("Content-Type", contentType)
		if res, err := j.client.Do(req); err == nil {
			return newJsHttpResponse(j, name, res)
		} else {
			j.logError(err, name)
		}
	} else {
		j.logError(err, name)
	}
	return nil
}

func (j *jsHttp) Patch(url string, contentType string, body string) *jsHttpResponse {
	const name = "http.Patch()"
	var bodyReader io.Reader
	if len(body) > 0 {
		bodyReader = strings.NewReader(body)
	}
	if req, err := http.NewRequest(http.MethodPatch, url, bodyReader); err == nil {
		req.Header.Set("Content-Type", contentType)
		if res, err := j.client.Do(req); err == nil {
			return newJsHttpResponse(j, name, res)
		} else {
			j.logError(err, name)
		}
	} else {
		j.logError(err, name)
	}
	return nil
}

func (j *jsHttp) Delete(url string) *jsHttpResponse {
	const name = "http.Delete()"
	if req, err := http.NewRequest(http.MethodDelete, url, nil); err == nil {
		if res, err := j.client.Do(req); err == nil {
			return newJsHttpResponse(j, name, res)
		} else {
			j.logError(err, name)
		}
	} else {
		j.logError(err, name)
	}
	return nil
}

func (j *jsHttp) logError(err error, fname string) {
	if j.core.shortcutErrorLogger != nil {
		j.core.shortcutErrorLogger.Error(err, &j.ah, jsCallInfo(j.rt, fname)...)
	}
	if j.rt.Get("exceptions").ToBoolean() {
		panic(j.rt.ToValue(err.Error()))
	}
}

type jsHttpRequest struct {
	jsh *jsHttp
	req *http.Request
}

func (r *jsHttpRequest) Send() *jsHttpResponse {
	res, err := r.jsh.client.Do(r.req)
	if err != nil {
		r.jsh.logError(err, "Request.Send()")
		return nil
	}
	return newJsHttpResponse(r.jsh, "Request.Send()", res)
}

func (r *jsHttpRequest) Method(args ...any) string {
	if len(args) > 0 {
		if m, ok := args[0].(string); ok {
			r.req.Method = strings.ToUpper(m)
		}
	}
	return r.req.Method
}

func (r *jsHttpRequest) Url(args ...any) string {
	if len(args) > 0 {
		if s, ok := args[0].(string); ok {
			if u, err := url.Parse(s); err == nil {
				r.req.URL = u
			} else {
				r.jsh.logError(err, "Request.Url()")
			}
		}
	}
	return r.req.URL.String()
}

func (r *jsHttpRequest) SetBody(value string) *jsHttpRequest {
	r.req.Body = io.NopCloser(strings.NewReader(value))
	r.req.ContentLength = int64(len(value))
	return r
}

func (r *jsHttpRequest) SetHeader(name string, value string) *jsHttpRequest {
	r.req.Header.Set(name, value)
	return r
}

func (r *jsHttpRequest) SetBasicAuth(username string, password string) *jsHttpRequest {
	r.req.SetBasicAuth(username, password)
	return r
}

func newJsHttpResponse(jsh *jsHttp, fname string, res *http.Response) *jsHttpResponse {
	result := &jsHttpResponse{res: res}
	if res.Body != nil {
		defer func() {
			_ = res.Body.Close()
		}()
		if res.ContentLength > jsh.maxResponseSize {
			jsh.logError(fmt.Errorf("content length exceeds maximum of %d bytes", jsh.maxResponseSize), fname)
			return nil
		}
		data, err := io.ReadAll(io.LimitReader(res.Body, jsh.maxResponseSize+1))
		if err != nil {
			jsh.logError(err, fname)
			return nil
		}
		if int64(len(data)) > jsh.maxResponseSize {
			jsh.logError(fmt.Errorf("response size exceeds maximum of %d bytes", jsh.maxResponseSize), fname)
			return nil
		}
		result.body = string(data)
	}
	return result
}

type jsHttpResponse struct {
	res  *http.Response
	body string
}

func (r *jsHttpResponse) Body() string {
	return r.body
}

func (r *jsHttpResponse) StatusCode() int {
	return r.res.StatusCode
}

func (r *jsHttpResponse) ContentLength() int64 {
	return r.res.ContentLength
}

func (r *jsHttpResponse) Headers() map[string]any {
	result := make(map[string]any, len(r.res.Header))
	for k, v := range r.res.Header {
		if len(v) == 1 {
			result[k] = v[0]
		} else {
			result[k] = v
		}
	}
	return result
}
