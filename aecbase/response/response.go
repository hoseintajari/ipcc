package response

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/log"
	"company/ipcc/aecbase/middleware"
	"company/ipcc/aecbase/translate"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

const (
	actionRead   = "Error in receiving information"
	actionUpdate = "Error updating information"
	actionSave   = "Error in saving information"
	actionDelete = "Error deleting information"
)

type Response struct {
	HTTPStatusCode int    `json:"httpStatusCode"`
	code           string `json:"code"`
	ErrorMessage   error  `json:"error"`
	DebugMessage   error  `json:"debugMsg"`
	AdditionalInfo echo.Map
}

func (m Response) JSON(c echo.Context) error {
	if m.ErrorMessage != nil {
		m.code = strings.Split(m.ErrorMessage.Error(), "|")[0]
		m.log(c)
		return echo.NewHTTPError(m.HTTPStatusCode, m.rest(c))

	}
	m.HTTPStatusCode = 200
	m.code = "200"

	m.log(c)

	return c.JSON(m.HTTPStatusCode, m.rest(c))
}

func (m *Response) rest(c echo.Context) echo.Map {
	resp := echo.Map{
		"code": m.code,
	}
	var errmsg, debugmsg = "", ""
	if m.ErrorMessage != nil {
		errmsg = translate.Translate(c.Request().Context(), m.ErrorMessage.Error())
	}

	resp["error"] = errmsg

	for key, value := range m.AdditionalInfo {
		resp[key] = value
	}

	if m.DebugMessage != nil {
		customError, ok := m.DebugMessage.(*errors.Error)
		args := []translate.Arg{}
		if ok {
			args = customError.Params()
		}
		debugmsg = translate.Translate(c.Request().Context(), m.DebugMessage.Error(), args...)
		if debugmsg == m.DebugMessage.Error() {
			debugmsg = translate.Translate(c.Request().Context(), generateErrorMessage(c))

		}
	}

	resp["debug_msg"] = debugmsg
	return resp
}

func (m *Response) log(c echo.Context) {
	// g := c.(*middleware.Global)
	rest := m.rest(c)
	rest["debug_org_msg"] = ""
	if m.DebugMessage != nil {
		rest["debug_org_msg"] = m.DebugMessage.Error()
	}
	// ctx := log.NewContextWithValue(context.Background(), g.Body, rest, "", m.HTTPStatusCode, c.Request().RequestURI, c.Request().Method,
	// 	log.HandlerLayerType, time.Since(g.Start).String(), c.Request().UserAgent(), c.RealIP(), c.Request().Referer(), g.Start)
	ctx := c.Request().Context()
	ctx = log.SetResponseBodyToLoggerContext(ctx, rest)
	ctx = log.SetStatusCodeToLoggerContext(ctx, m.HTTPStatusCode)
	customError, ok := m.DebugMessage.(*errors.Error)
	if ok {
		ctx = log.SetStackToLoggerContext(ctx, customError.Stack())
	}
	if m.ErrorMessage != nil {
		log.Error(ctx, "request got error")
		return
	}

	log.Info(ctx, "request was successful")
}

func generateErrorMessage(c echo.Context) string {
	g := c.(*middleware.Global)
	action := ""
	switch c.Request().Method {
	case http.MethodGet:
		action = actionRead
	case http.MethodPut:
		action = actionUpdate
	case http.MethodPost:
		action = actionSave
	case http.MethodDelete:
		action = actionDelete
	}
	url := c.Request().RequestURI

	//reports
	if c.Request().Method == http.MethodPost && (strings.Contains(url, "/load") || strings.Contains(url, "/list") || strings.Contains(url, "/report")) {
		action = actionRead
	}

	//upsert api
	if c.Request().Method == http.MethodPost && ((g.Body["id"] != "" && g.Body["id"] != nil) || (g.Body["uuid"] != "" && g.Body["uuid"] != nil)) {
		action = actionUpdate
	}
	return action
}
