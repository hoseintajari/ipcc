package core

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/response"
	"company/ipcc/aecbase/validator"
	"company/ipcc/aecbase/web"
	"strconv"

	"github.com/labstack/echo/v4"
)

func queueInfo(c echo.Context) error {
	dateStr := c.QueryParam("date")

	date, err := validateDate(dateStr, "2006-01-02")
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	queueInfo, err := getQueueInfo(c.Request().Context(), date)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": queueInfo},
	}.JSON(c)
}

func memberInfo(c echo.Context) error {
	queue := c.QueryParam("queueId")

	if err := validateQueue(queue); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	memberInfo, err := getMemberInfo(c.Request().Context(), queue)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": memberInfo},
	}.JSON(c)
}

func agentInfo(c echo.Context) error {
	queue := c.QueryParam("queueId")
	pagination := web.NewPagination(c)
	if err := validateQueue(queue); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	agentInfo, err := getAgentInfo(c.Request().Context(), queue, &pagination)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": agentInfo},
	}.JSON(c)
}

func averageGraph(c echo.Context) error {
	dateStr := c.QueryParam("date")

	date, err := validateDate(dateStr, "2006-01-02")
	queue := c.QueryParam("queueId")
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := validateQueue(queue); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	agentInfo, err := getGraph(c.Request().Context(), queue, date)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": agentInfo},
	}.JSON(c)
}

func callcenterKPI(c echo.Context) error {
	dateStr := c.QueryParam("date")

	date, err := validateDate(dateStr, "2006-01-02")
	queue := c.QueryParam("queueId")
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := validateQueue(queue); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	agentInfo, err := getCallCenterKPI(c.Request().Context(), queue, date)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": agentInfo},
	}.JSON(c)
}

func getCallCount(c echo.Context) error {
	dateStr := c.QueryParam("date")

	date, err := validateDate(dateStr, "2006-01-02")
	queue := c.QueryParam("queueId")
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := validateQueue(queue); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	info, err := getCallCenterGraph(c.Request().Context(), queue, date)
	if err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.NotFound),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"data": info},
	}.JSON(c)
}

func agentDrop(c echo.Context) error {
	extension := c.QueryParam("extension")
	spyExtension := c.QueryParam("spyExtension")
	uuid := c.QueryParam("uuid")
	destination := c.QueryParam("activeCall")
	option, _ := strconv.Atoi(c.QueryParam("option"))

	if err := validateAgentDrop(extension, spyExtension, uuid, uint(option)); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := doAgentDrop(c.Request().Context(), extension, spyExtension, uuid, destination, uint(option)); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.UpdateData),
			DebugMessage:   err,
		}.JSON(c)

	}
	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)
}

func hangupCallHandler(c echo.Context) error {
	sessionUUID := c.QueryParam("uuid")
	userExtension := c.QueryParam("userExtension")

	if err := validator.Validate(sessionUUID); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := validator.Validate(userExtension); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.Validation),
			DebugMessage:   err,
		}.JSON(c)
	}

	if err := hangupCall(c.Request().Context(), sessionUUID, userExtension); err != nil {
		return response.Response{
			HTTPStatusCode: 400,
			ErrorMessage:   errors.New(errors.UpdateData),
			DebugMessage:   err,
		}.JSON(c)
	}

	return response.Response{
		HTTPStatusCode: 200,
		AdditionalInfo: echo.Map{"msg": "Done"},
	}.JSON(c)
}
