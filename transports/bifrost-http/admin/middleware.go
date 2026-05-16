package admin

import (
	"bytes"
	"encoding/json"
	"os"
	"strconv"

	"github.com/valyala/fasthttp"
)

var adminAPIKey string

func InitAPIKey() {
	adminAPIKey = os.Getenv("BIFROST_ADMIN_API_KEY")
}

func APIKeyMiddleware(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		if adminAPIKey == "" {
			next(ctx)
			return
		}

		auth := string(ctx.Request.Header.Peek("Authorization"))
		const prefix = "Bearer "
		if len(auth) < len(prefix) || auth[:len(prefix)] != prefix {
			ctx.SetStatusCode(fasthttp.StatusUnauthorized)
			ctx.SetBodyString(`{"error":"unauthorized"}`)
			return
		}

		token := auth[len(prefix):]
		if token != adminAPIKey {
			ctx.SetStatusCode(fasthttp.StatusUnauthorized)
			ctx.SetBodyString(`{"error":"unauthorized"}`)
			return
		}

		next(ctx)
	}
}

func ReadJSON(ctx *fasthttp.RequestCtx, v interface{}) error {
	body := ctx.Request.Body()
	if len(body) == 0 {
		return &parseError{msg: "empty request body"}
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

type parseError struct{ msg string }

func (e *parseError) Error() string { return e.msg }

func PathParam(ctx *fasthttp.RequestCtx, name string) string {
	return string(ctx.UserValue(name).(string))
}

func QueryParam(ctx *fasthttp.RequestCtx, name string) string {
	return string(ctx.QueryArgs().Peek(name))
}

func QueryParamInt(ctx *fasthttp.RequestCtx, name string, def int) int {
	v := QueryParam(ctx, name)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
