package mzerolog

import (
	"net/http"
	"time"

	"github.com/AlexHeadGU/order-service/internal/pkg/http/httph"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type middleware struct {
	log zerolog.Logger

	fromOptions struct {
		skipper func(r *http.Request) bool
	}
}

func (m *middleware) Callback(c *gin.Context) {
	timeStart := time.Now()

	c.Next()

	err := httph.ErrorGet(c.Request)

	if m.fromOptions.skipper(c.Request) {
		return
	}

	var msg string
	if err == nil {
		msg = c.Request.Method + " " + c.Request.RequestURI + " finished with no error"
	} else {
		msg = c.Request.Method + " " + c.Request.RequestURI + " finished (or aborted) with error"
	}

	var event *zerolog.Event
	if err == nil {
		event = m.log.Debug()
	} else {
		event = m.log.Error()
	}

	event.
		Err(err).
		Ctx(c.Request.Context()).
		Dur("exec_time", time.Since(timeStart)).
		Str("client_ip", c.ClientIP()).
		Msg(msg)
}

func NewMiddleware(opts ...Option) gin.HandlerFunc {
	m := &middleware{
		log: log.Logger,
	}
	m.fromOptions.skipper = defaultSkipper

	for _, opt := range opts {
		opt(m)
	}

	return m.Callback
}

func defaultSkipper(*http.Request) bool {
	return false
}
